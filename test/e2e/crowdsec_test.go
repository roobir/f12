package e2e

// Blocking listed addresses in a real Envoy.

import (
	"testing"

	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
)

func TestListedAddresses(t *testing.T) {
	r := start(t)
	p := newReputation(t, "192.0.2.1", "10.0.0.1", "2001:db8::1")
	s := r.follow(r.keeper().Set)
	r.useCrowdSec(p, model.CrowdSecBlock)
	r.eventually("a listed address to be blocked", func() bool { return r.from("192.0.2.1", "x.test") == 403 })
	for _, c := range []struct {
		what, visitor, host string
		headers             []string
		want                int
	}{
		{"a listed IPv6 address", "2001:db8::1", "x.test", nil, 403},
		{"any other", "192.0.2.2", "x.test", nil, 200},
		{"one that claims to be listed", "192.0.2.2", "x.test", []string{"X-F12-Listed", "blocked"}, 200},
		{"a listed one that sends the header empty", "192.0.2.1", "x.test", []string{"X-F12-Listed", ""}, 403},
		{"a network that is never blocked", "10.0.0.1", "x.test", nil, 200},
		{"a site for everyone", "192.0.2.1", "open.test", nil, 200},
	} {
		if got := r.from(c.visitor, c.host, c.headers...); got != c.want {
			t.Errorf("%s: %d, want %d", c.what, got, c.want)
		}
	}
	figures := live.NewSampler(r.engine.AdminSocket())
	if got := r.markFrom("192.0.2.1", "x.test"); got != "L-" {
		t.Errorf("the support ID of a listed visitor starts with %q", got)
	}
	r.eventually("blocked requests in the figures", func() bool { return figures.Sample(t.Context()).Listed >= 3 })

	p.set(true)
	s.Wake()
	r.eventually("the outage to be noticed", func() bool { return !s.Status().Connected })
	if got := r.from("192.0.2.1", "x.test"); got != 403 {
		t.Errorf("the outage ends a block: %d", got)
	}
	if got := r.from("192.0.2.2", "x.test"); got != 200 {
		t.Errorf("the outage closes the site: %d", got)
	}
	p.set(false, "192.0.2.2")
	s.Wake()
	r.eventually("the new list", func() bool { return r.from("192.0.2.1", "x.test") == 200 && r.from("192.0.2.2", "x.test") == 403 })

	r.crowdSecMode(p, model.CrowdSecWatch)
	r.commit()
	r.eventually("requests to be counted only", func() bool { return r.from("192.0.2.2", "x.test") == 200 })
	before := figures.Sample(t.Context()).Listed
	r.from("192.0.2.2", "x.test")
	r.eventually("the count to go on", func() bool { return figures.Sample(t.Context()).Listed > before })
	r.crowdSecMode(p, model.CrowdSecOff)
	r.commit()
	if got := r.from("192.0.2.2", "x.test"); got != 200 {
		t.Errorf("switched off: %d", got)
	}
}

func TestListedAddressesOnAnotherHost(t *testing.T) {
	r := startRig(t, true)
	p := newReputation(t, "192.0.2.1")
	r.follow(r.fleet.OfferBlocklist)
	stop := r.startAgent()
	defer func() { stop() }()
	r.hostIs("current")
	r.useCrowdSec(p, model.CrowdSecBlock)
	r.eventually("the host to block", func() bool { return r.from("192.0.2.1", "x.test") == 403 })
	if got := r.from("192.0.2.2", "x.test"); got != 200 {
		t.Errorf("another address: %d", got)
	}
}

// TestALongList is about time and memory: this many addresses must neither be refused nor stop traffic.
func TestALongList(t *testing.T) {
	r := start(t)
	p, k := newReputation(t), r.keeper()
	r.follow(func(blocklist.List) {})
	r.useCrowdSec(p, model.CrowdSecBlock)
	long, err := blocklist.Decode(manyAddresses(blocklist.Max))
	if err != nil {
		t.Fatal(err)
	}
	stop := r.load(r.url("open.test", "/"))
	k.Set(long)
	r.eventually("the long list", func() bool { return r.from("20.0.0.1", "x.test") == 403 && r.from("20.6.26.125", "x.test") == 403 })
	r.noFailures(stop)
	if got := r.from("20.0.0.2", "x.test"); got != 200 {
		t.Errorf("a neighbour: %d", got)
	}
}
