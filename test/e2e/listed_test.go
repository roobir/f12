package e2e

// Requests of listed addresses on their way from a real Envoy to F12.

import (
	"testing"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/model"
)

func TestOnlyListedRequestsAreReported(t *testing.T) {
	r := start(t)
	p := newReputation(t, "192.0.2.1", "10.0.0.1")
	r.follow(r.keeper().Set)
	r.useCrowdSec(p, model.CrowdSecBlock)
	r.eventually("a listed address to be blocked", func() bool { return r.from("192.0.2.1", "x.test") == 403 })
	for _, mode := range []string{model.CrowdSecBlock, model.CrowdSecWatch} {
		blocked := mode == model.CrowdSecBlock
		if !blocked {
			r.crowdSecMode(p, mode)
			r.commit()
			r.eventually("watching", func() bool { return r.from("192.0.2.1", "x.test") == 200 })
			time.Sleep(1500 * time.Millisecond) // Envoy sends once a second
			r.requests.Take(1000)
		}
		r.from("192.0.2.1", "x.test")
		r.from("192.0.2.2", "x.test")    // not listed
		r.from("10.0.0.1", "x.test")     // never blocked
		r.from("192.0.2.1", "open.test") // this site lets them in
		got := map[access.Request]bool{}
		r.eventually("a report", func() bool {
			more, _ := r.requests.Take(1000)
			for _, q := range more {
				got[access.Request{Client: q.Client, Host: q.Host, Listed: q.Listed, Blocked: q.Blocked}] = true
			}
			return len(got) > 0
		})
		time.Sleep(1500 * time.Millisecond)
		if want := (access.Request{Client: "192.0.2.1", Host: "x.test", Listed: "s", Blocked: blocked}); len(got) != 1 || !got[want] {
			t.Errorf("%s: %+v", mode, got)
		}
		if late, _ := r.requests.Take(1000); len(late) > 0 {
			t.Errorf("%s: also %+v", mode, late)
		}
	}
}
