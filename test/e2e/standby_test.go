package e2e

// Taking a host out of service with a real Envoy.

import (
	"testing"

	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/hosts"
)

func TestStandbyFailsTheHealthCheckAndNothingElse(t *testing.T) {
	r := startRig(t, true)
	defer r.startAgent()()
	r.hostIs(hosts.Current)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	other := r.host()
	other.ID, other.State = "other", hosts.Current
	finish := r.load(r.url("x.test", "/"))
	for _, on := range []bool{true, false} {
		if _, err := r.fleet.SetStandby(t.Context(), []hosts.View{r.host(), other}, r.host().ID, on); err != nil {
			t.Fatal(err)
		}
		r.eventually("the host to follow", func() bool {
			up, away := engine.State(t.Context(), engine.AdminSocket(r.dir))
			return up && away == on && r.host().Away == on && r.host().EngineUp
		})
	}
	r.noFailures(finish)
}
