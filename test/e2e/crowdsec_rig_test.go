package e2e

// A stand-in for CrowdSec, and what the f12 process does with its answers.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

type reputation struct {
	*httptest.Server
	mu     sync.Mutex
	listed []string
	down   bool
}

func newReputation(t *testing.T, listed ...string) *reputation {
	p := &reputation{listed: listed}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.down || r.Header.Get("X-Api-Key") != "key" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		news := []map[string]any{}
		for i, a := range p.listed {
			news = append(news, map[string]any{"id": i + 1, "type": "ban", "scope": "Ip", "value": a, "duration": "1h0m0s"})
		}
		json.NewEncoder(w).Encode(map[string]any{"new": news, "deleted": nil})
	}))
	t.Cleanup(p.Close)
	return p
}

func (p *reputation) set(down bool, listed ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down, p.listed = down, listed
}

// follow does what the f12 process does for the Envoy beside it, or for other hosts.
func (r *rig) follow(publish func(blocklist.List)) *crowdsec.Service {
	s := crowdsec.New(r.ctl.CrowdSec, publish)
	r.ctl.Changed = s.Wake
	ctx, cancel := context.WithCancel(context.Background())
	var done sync.WaitGroup
	done.Go(func() { s.Run(ctx) })
	down := r.controlDown
	r.controlDown = func() { cancel(); done.Wait(); down() }
	return s
}

func (r *rig) keeper() *blocklist.Keeper {
	k, err := blocklist.Open(r.dir)
	if err != nil {
		r.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.t.Cleanup(cancel)
	go k.Run(ctx)
	return k
}

// useCrowdSec publishes a site that sees the visitor's address in X-Forwarded-For.
func (r *rig) useCrowdSec(p *reputation, mode string) {
	r.t.Helper()
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprintf(w, "listed=%q", req.Header.Get("X-F12-Listed"))
	}))
	r.t.Cleanup(backend.Close)
	r.crowdSecMode(p, mode)
	r.put("pools", "p", pool("p", member(r.t, backend)))
	r.put("sites", "s", site("s", "x.test", "p"))
	open := site("open", "open.test", "p")
	open.AnyReputation = true
	r.put("sites", "open", open)
	if err := r.store.SetCrowdSecKey(r.t.Context(), p.URL, "key"); err != nil {
		r.t.Fatal(err)
	}
	r.commit()
}

func (r *rig) crowdSecMode(p *reputation, mode string) {
	r.t.Helper()
	r.put("settings", store.SettingsID, model.Settings{TrustedProxies: []string{"127.0.0.1/32"}, PublicHTTPSPort: r.https,
		CrowdSec: &model.CrowdSec{Mode: mode, URL: p.URL, NeverBlock: []string{"10.0.0.0/8"}}})
}

func (r *rig) from(visitor, host string, headers ...string) int {
	res, body := r.get(r.url(host, "/"), append(headers, "X-Forwarded-For", visitor)...)
	if res.StatusCode == http.StatusOK && body != `listed=""` {
		r.t.Errorf("the app sees F12's own header: %s", body)
	}
	return res.StatusCode
}

// markFrom returns the letter in the support ID that a visitor gets.
func (r *rig) markFrom(visitor, host string) string {
	_, body := r.get(r.url(host, "/"), "Accept", "text/html", "X-Forwarded-For", visitor)
	if id := supportID.FindStringSubmatch(body); id != nil {
		return id[1]
	}
	return "no page: " + body
}

// manyAddresses lists every other address from 20.0.0.1.
func manyAddresses(n int) []byte {
	out, in := io.Pipe()
	go func() {
		for i := range n {
			a := 2*i + 1
			fmt.Fprintf(in, "20.%d.%d.%d/32 4000000000\n", a>>16, a>>8&255, a&255)
		}
		in.Close()
	}()
	raw, _ := io.ReadAll(out)
	return raw
}
