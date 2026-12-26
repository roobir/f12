package e2e

// The figures of a site whose backends are all down.

import (
	"net/http"
	"testing"

	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
)

func TestFailedRequestsAreCounted(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", model.Member{Address: "127.0.0.1", Port: 1, Weight: 1, State: model.MemberEnabled}))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	sampler := live.NewSampler(engine.AdminSocket(r.dir))
	if _, known := sampler.Sample(t.Context()).Sites["s"]; !known {
		t.Error("a site without requests must be known, or it looks as if it was not published")
	}
	for range 20 {
		if res, _ := r.get(r.url("x.test", "/")); res.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("got %s", res.Status)
		}
	}
	if s := sampler.Sample(t.Context()).Sites["s"]; s.PerSecond == 0 || s.Errors != s.PerSecond || !s.Failing {
		t.Errorf("%.1f errors in %.1f requests per second, failing: %v", s.Errors, s.PerSecond, s.Failing)
	}
}
