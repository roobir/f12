// size-exception: the shared harness and the main flow read best together.

package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/authority"
	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/history"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/syslog"
	"github.com/roobir/f12/internal/watch"
	"github.com/roobir/f12/internal/xds"
)

const password = "correct horse battery"

type rig struct {
	api    *Server
	t      *testing.T
	store  *store.Store
	server *httptest.Server
	client *http.Client
}

func newRig(t *testing.T) *rig {
	t.Parallel()
	return newSecondRig(t)
}

// newSecondRig is for tests that already have one.
func newSecondRig(t *testing.T) *rig {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, t.TempDir(), box)
	fleet, err := hosts.New(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	ctl := control.New(st, xds.New(), fleet, control.Options{Local: true, Bind: "127.0.0.1", HTTPPort: 1, HTTPSPort: 2})
	if err := ctl.Restore(t.Context()); err != nil {
		t.Fatal(err)
	}
	firewall, err := rules.New(t.Context(), rules.Options{Store: st, Image: rulesIn(t)})
	if err != nil {
		t.Fatal(err)
	}
	firewall.Dir, firewall.Control = t.TempDir(), ctl
	export, err := syslog.New(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Store: st, Control: ctl, ACME: acme.NewManager(st, ctl.Refresh), Own: authority.NewService(st, ctl.Refresh), Live: live.New(live.NewSampler("/none").Sample), Hosts: fleet, Rules: firewall, CrowdSec: crowdsec.New(ctl.CrowdSec, func(blocklist.List) {}), Syslog: export, LocalEngine: true, Setup: &Setup{Token: "code", Done: func() {}},
		Web: fstest.MapFS{"index.html": {Data: []byte("start page")}}, EngineUp: func(context.Context) bool { return false }}
	s.Watch = &watch.Service{Store: st, Control: ctl, Hosts: fleet, Live: s.Live, Machine: machine.New(t.TempDir()), CrowdSec: s.CrowdSec, Syslog: export, Local: true}
	if err := s.Watch.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.History = history.New(st, func() map[string]machine.Health { return nil })
	s.Live.Keep = s.History.Add
	server := httptest.NewTLSServer(s.Handler())
	t.Cleanup(server.Close)
	r := &rig{t: t, api: s, store: st, server: server}
	r.client = r.browser()
	return r
}

// stopClock keeps a lockout of one second from ending while a busy computer still tests it.
func (r *rig) stopClock() {
	now := time.Now()
	r.api.attempts.Now = func() time.Time { return now }
}

// browser is a separate client with its own cookies.
func (r *rig) browser() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Transport: r.server.Client().Transport, Jar: jar}
}

func (r *rig) call(c *http.Client, method, path, body string, headers ...string) (int, string, http.Header) {
	r.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, r.server.URL+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := c.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(out), res.Header
}

func (r *rig) expect(status int, method, path, body string) string {
	r.t.Helper()
	got, out, _ := r.call(r.client, method, path, body)
	if got != status {
		r.t.Fatalf("%s %s: %d instead of %d: %s", method, path, got, status, out)
	}
	return out
}

func (r *rig) setUp() {
	r.t.Helper()
	r.expect(200, "POST", "/api/v1/setup", `{"token":"code","name":"Admin","password":"`+password+`","view":"quick"}`)
}

func TestFirstRun(t *testing.T) {
	r := newRig(t)
	r.expect(401, "POST", "/api/v1/setup", `{"token":"guess","name":"a","password":"`+password+`","view":"quick"}`)
	r.expect(400, "POST", "/api/v1/setup", `{"token":"code","name":"a","password":"short","view":"quick"}`)
	r.setUp()
	if out := r.expect(200, "GET", "/api/v1/me", ""); !strings.Contains(out, `"name":"admin"`) || strings.Contains(out, "argon2") {
		t.Errorf("signed-in user: %s", out)
	}
	r.expect(409, "POST", "/api/v1/setup", `{"token":"code","name":"second","password":"`+password+`","view":"quick"}`)
}

func TestEditPublishAudit(t *testing.T) {
	r := newRig(t)
	r.setUp()
	pool := `{"kind":"pools","id":"p","version":0,"body":{"id":"p","name":"web","algorithm":"round_robin","members":[{"address":"192.0.2.1","port":80,"weight":1,"group":0,"state":"enabled"}],"minActive":0,"persistence":{"kind":""},"upstreamTls":{"enabled":false,"verify":false},"limits":{"maxConnections":0,"maxPending":0,"maxRetries":0,"connectTimeoutSecs":0},"outlier":{"enabled":false,"errors":0,"ejectSecs":0,"maxEjectPercent":0},"http2":false}}`
	site := `{"kind":"sites","id":"s","version":0,"body":{"id":"s","name":"git","enabled":true,"kind":"http","hostnames":["git.test"],"poolId":"p","allowHttp":false,"idleSecs":0,"allowFrom":[],"maintenance":false,"rules":[]}}`
	if out := r.expect(422, "PUT", "/api/v1/draft", "["+site+"]"); !strings.Contains(out, `"field":"poolId"`) {
		t.Errorf("a site without a pool: %s", out)
	}
	r.expect(422, "PUT", "/api/v1/draft", strings.ReplaceAll("["+pool+"]", `"id":"p"`, `"id":"../p"`))
	r.expect(200, "PUT", "/api/v1/draft", "["+pool+","+site+"]")
	var changes []store.Change
	if err := json.Unmarshal([]byte(r.expect(200, "GET", "/api/v1/changes", "")), &changes); err != nil || len(changes) != 2 || changes[1].What != "added" {
		t.Errorf("changes %+v %v", changes, err)
	}
	r.expect(200, "POST", "/api/v1/publish", `{"comment":"first site"}`)
	if out := r.expect(200, "GET", "/api/v1/changes", ""); strings.TrimSpace(out) != "[]" {
		t.Errorf("changes after publishing: %s", out)
	}
	log := r.expect(200, "GET", "/api/v1/audit", "")
	for _, want := range []string{"signed in", "changed draft", "pools/p and 1 more", "published", "version 2"} {
		if !strings.Contains(log, want) {
			t.Errorf("the audit log lacks %q: %s", want, log)
		}
	}
}

func TestSecretsNeverComeBack(t *testing.T) {
	r := newRig(t)
	r.setUp()
	r.expect(409, "POST", "/api/v1/certificates", `{"names":["*.example.test"]}`)
	r.expect(204, "PUT", "/api/v1/acme/account", `{"email":"a@example.test","provider":"cloudflare","fields":{"token":"s3cret-token"}}`)
	for _, path := range []string{"acme/account", "audit", "draft", "certificates", "status"} {
		if out := r.expect(200, "GET", "/api/v1/"+path, ""); strings.Contains(out, "s3cret") {
			t.Errorf("%s shows the token: %s", path, out)
		}
	}
	r.expect(200, "POST", "/api/v1/certificates", `{"names":["*.example.test","example.test"]}`)
	r.expect(422, "POST", "/api/v1/certificates", `{"names":["localhost"]}`)
	r.expect(422, "POST", "/api/v1/certificates", `{"names":["*.example.test"],"kind":"dsa"}`)
}

func TestPages(t *testing.T) {
	r := newRig(t)
	status, body, h := r.call(r.client, "GET", "/sites/abc", "")
	if status != 200 || body != "start page" {
		t.Errorf("client-side route: %d %q", status, body)
	}
	if !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("security headers: %v", h)
	}
	r.expect(404, "GET", "/api/v1/nothing", "")
}
