package e2e

// Request limits in a real Envoy.

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func TestLimitPerVisitor(t *testing.T) {
	r := start(t)
	backend := httptest.NewServer(http.HandlerFunc(hello))
	t.Cleanup(backend.Close)
	r.put("settings", store.SettingsID, model.Settings{TrustedProxies: []string{"127.0.0.1/32"}, PublicHTTPSPort: r.https})
	r.put("pools", "p", pool("p", member(t, backend)))
	s := site("s", "x.test", "p")
	s.Limit = &model.Limit{Requests: 5, Seconds: 600}
	s.Rules = []model.Rule{{Name: "sign-in", PathKind: "exact", Path: "/login", Action: "pool", PoolID: "p", Limit: &model.Limit{Requests: 2, Seconds: 600}}}
	r.put("sites", "s", s)
	r.put("sites", "open", site("open", "open.test", "p"))
	r.commit()

	allowed := func(host, path, visitor string) (n int) {
		for range 8 {
			res, _ := r.get(r.url(host, path), "X-Forwarded-For", visitor)
			switch {
			case res.StatusCode == 200:
				n++
			case res.StatusCode != 429 || res.Header.Get("Retry-After") == "":
				t.Errorf("%s%s: %d, Retry-After %q", host, path, res.StatusCode, res.Header.Get("Retry-After"))
			}
		}
		return n
	}
	for _, c := range []struct {
		what, host, path, visitor string
		want                      int
	}{
		{"a visitor", "x.test", "/", "192.0.2.1", 5},
		{"the same one on another page", "x.test", "/other", "192.0.2.1", 0},
		{"a page with its own limit", "x.test", "/login", "192.0.2.1", 2},
		{"another visitor", "x.test", "/", "192.0.2.2", 5},
		{"an IPv6 visitor", "x.test", "/", "2001:db8:0:1::1", 5},
		{"another address of the same IPv6 network", "x.test", "/", "2001:db8:0:1:ffff::2", 0},
		{"another IPv6 network", "x.test", "/", "2001:db8:0:2::1", 5},
		{"a site without a limit", "open.test", "/", "192.0.2.1", 8},
	} {
		if got := allowed(c.host, c.path, c.visitor); got != c.want {
			t.Errorf("%s: %d of 8 allowed, want %d", c.what, got, c.want)
		}
	}

	sampler := live.NewSampler(r.engine.AdminSocket())
	sampler.Sample(t.Context())
	allowed("x.test", "/", "192.0.2.1")
	r.eventually("refused requests in the figures", func() bool { return sampler.Sample(t.Context()).Sites["s"].Refused > 0 })
}

func TestLimitRefills(t *testing.T) {
	r := start(t)
	backend := httptest.NewServer(http.HandlerFunc(hello))
	t.Cleanup(backend.Close)
	r.put("pools", "p", pool("p", member(t, backend)))
	s := site("s", "x.test", "p")
	s.Limit = &model.Limit{Requests: 4, Seconds: 2}
	r.put("sites", "s", s)
	r.commit()
	refused := false
	for range 12 {
		res, _ := r.get(r.url("x.test", "/"))
		refused = refused || res.StatusCode == 429
	}
	if !refused {
		t.Error("nothing was refused")
	}
	time.Sleep(1100 * time.Millisecond) // half the time gives two requests, not four and not none
	if res, _ := r.get(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("after a while: %d", res.StatusCode)
	}
}
