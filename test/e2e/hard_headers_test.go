package e2e

// Headers made to keep the scripts of F12 busy. A pattern that tries every way to split a long run of
// characters takes seconds, and a worker of Envoy serves nobody else meanwhile.

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
)

func (r *rig) quick(host, path string, headers ...string) {
	r.t.Helper()
	best := time.Hour
	for range 3 { // a busy computer makes single ones slow
		begin := time.Now()
		r.get(r.url(host, path), headers...)
		best = min(best, time.Since(begin))
	}
	if best > 200*time.Millisecond {
		r.t.Errorf("%s of %d bytes took %s", headers[0], len(headers[1]), best)
	}
}

func TestHardCookiesOnOpenPaths(t *testing.T) {
	r := start(t)
	r.protect()
	r.quick("x.test", "/hook", "Cookie", "__Host-f12-; a"+strings.Repeat(" ", 50_000)+"b")
}

func TestHardOriginsOfRewrittenSites(t *testing.T) {
	r := rewriteRig(t, model.RewriteProfile{Match: "*.home.test", To: "*.cloud.home.test"})
	for _, name := range []string{"Origin", "Referer"} {
		for _, hard := range []string{"http://" + strings.Repeat("1", 50_000) + ":x", "http://x:" + strings.Repeat("1", 50_000) + "x", strings.Repeat("a", 50_000)} {
			r.quick("app.home.test", "/", name, hard)
		}
	}
}

// The ready-made script for the address of the visitor reads a header that visitors can send through a proxy in front.
func TestHardAddressesInTheReadyMadeScript(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("scripts", "v", model.Script{ID: "v", Name: "v", Source: template(t, "Tell the app who visits") +
		"\nlocal f = envoy_on_request\nfunction envoy_on_request(h) f(h); h:headers():replace('x-added', h:headers():get('x-real-ip') or 'none') end"})
	r.put("settings", "settings", model.Settings{TrustedProxies: []string{"127.0.0.0/8"}})
	s := site("s", "x.test", "p")
	s.ScriptIDs = []string{"v"}
	r.put("sites", "s", s)
	r.commit()
	for sent, want := range map[string]string{"": "none", "192.0.2.1": "192.0.2.1", "6.6.6.6,192.0.2.1": "192.0.2.1", "6.6.6.6, 2001:db8::1": "2001:db8::1"} {
		if _, body := r.get(r.url("x.test", "/"), "X-Forwarded-For", sent); !strings.HasSuffix(body, " x="+want) {
			t.Errorf("X-Forwarded-For %q gave %q, want %q", sent, body, want)
		}
	}
	r.quick("x.test", "/", "X-Forwarded-For", strings.Repeat("a", 50_000)+", 192.0.2.1")
}

// template returns a script that the interface offers.
func template(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../web/src/lib/script-templates.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(raw), `name: "`+name+`"`)
	_, after, _ = strings.Cut(after, "source: `")
	source, _, found := strings.Cut(after, "`")
	if !found {
		t.Fatalf("no script %q", name)
	}
	return source
}
