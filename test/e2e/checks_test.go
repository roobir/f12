package e2e

// Health checks: which name they ask for, and why a server fails.

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
)

func TestChecksUseTheNameOfTheSiteAndSayWhyTheyFail(t *testing.T) {
	r := start(t)
	var broken atomic.Bool
	app := http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Host != "app.internal" || broken.Load() {
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	plain, secure := httptest.NewServer(app), httptest.NewUnstartedServer(app)
	names := make(chan string, 1000)
	secure.TLS = &tls.Config{GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		names <- hello.ServerName
		return nil, nil
	}}
	secure.StartTLS()
	t.Cleanup(plain.Close)
	t.Cleanup(secure.Close)
	r.put("rewrites", "r", model.RewriteProfile{ID: "r", Name: "r", Match: "*.x.test", To: "*.internal"})
	r.put("monitors", "m", model.Monitor{ID: "m", Name: "m", Kind: "http", Path: "/", Interval: 1, Timeout: 1, Rise: 1, Fall: 1})
	for id, server := range map[string]*httptest.Server{"plain": plain, "secure": secure} {
		p := pool(id, member(t, server))
		p.MonitorID, p.UpstreamTLS.Enabled = "m", server == secure
		r.put("pools", id, p)
	}
	s := site("s", "app.x.test", "plain")
	s.RewriteID = "r"
	s.Rules = []model.Rule{{Name: "secure", PathKind: "prefix", Path: "/secure", Action: "pool", PoolID: "secure"}}
	r.put("sites", "s", s)
	r.commit()
	sampler := live.NewSampler(engine.AdminSocket(r.dir))
	state := func(id string) live.Member {
		if members := sampler.Sample(t.Context()).Pools[id]; len(members) == 1 {
			return members[0]
		}
		return live.Member{}
	}
	for _, id := range []string{"plain", "secure"} {
		r.eventually(id+" answers to its own name", func() bool { return state(id).State == live.Healthy })
	}
	if name := <-names; name != "app.internal" {
		t.Errorf("the check asked TLS for %q", name)
	}
	broken.Store(true)
	r.eventually("the reason", func() bool {
		m := state("plain")
		return m.State == live.Failed && m.Fault != nil && *m.Fault == live.Fault{Kind: live.FaultAnswer, Status: 400}
	})
	broken.Store(false)
	r.eventually("healthy again", func() bool { m := state("plain"); return m.State == live.Healthy && m.Fault == nil })
}
