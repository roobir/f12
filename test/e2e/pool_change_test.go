package e2e

// Changes to a pool that is already in use, and to nothing else.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestChangingOnlyAPool(t *testing.T) {
	r := start(t)
	backend := httptest.NewTLSServer(http.HandlerFunc(showHeaders))
	t.Cleanup(backend.Close)
	p := pool("p", member(t, backend))
	p.UpstreamTLS = model.UpstreamTLS{Enabled: true}
	r.put("pools", "p", p)
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	stop := r.load(r.url("x.test", "/"))
	for i := range 20 {
		p.Limits.MaxConnections = 500 + i
		r.put("pools", "p", p)
		r.commit() // fails if Envoy does not confirm
	}
	r.noFailures(stop)
	p.UpstreamTLS.Verify = true
	r.put("pools", "p", p)
	r.commit()
	if res, _ := r.get(r.url("x.test", "/")); res.StatusCode != 503 {
		t.Errorf("the certificate is for another name, but the answer is %d", res.StatusCode)
	}
}
