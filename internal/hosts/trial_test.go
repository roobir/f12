package hosts

// New settings reach one host first, and the others only if it does well.

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

func TestTrialThatGoesWell(t *testing.T) {
	p := newPair(t)
	done := p.try(300 * time.Millisecond)
	if reply := p.say(p.a, "two", 3); !reply.Watched {
		t.Error("the first host does not send figures")
	}
	if reply := p.say(p.b, "one", 1); !reply.Watched {
		t.Error("the other host does not send figures")
	}
	if got := p.runs(p.b); got != "one" {
		t.Errorf("the second host already runs %q", got)
	}
	list, _ := p.service.List(t.Context())
	for _, h := range list {
		if h.State != Current {
			t.Errorf("%s is %s during the trial", h.Name, h.State)
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := p.runs(p.a); got != "two" {
		t.Errorf("after the trial the first host is sent back to %q", got)
	}
	p.service.Offer(map[string][]byte{"default": []byte("two")})
	if got := p.runs(p.b); got != "two" {
		t.Errorf("the second host gets %q", got)
	}
}

func TestTrialThatGoesBadly(t *testing.T) {
	two := newOffer([]byte("two")).version
	for name, c := range map[string]struct {
		report func(p *pair)
		kind   error
		text   string
	}{
		"refused": {func(p *pair) { p.report(p.a, link.Report{EngineUp: true, Config: two, Problem: "no such cipher"}) }, xds.ErrRejected, "a: no such cipher"},
		"crashed": {func(p *pair) { p.report(p.a, link.Report{Config: two}) }, ErrHeldBack, "the proxy on a stopped"},
		"silent":  {func(*pair) {}, ErrHeldBack, "a got them first and has not confirmed"},
		"errors":  {func(p *pair) { p.say(p.b, "one", 1); p.say(p.a, "two", 60) }, ErrHeldBack, "60% of the answers of site s were server errors, compared with 1%"},
		"removed": {func(p *pair) {
			list, _ := p.service.List(p.Context())
			if _, err := p.service.Remove(p.Context(), list[0].ID); err != nil {
				p.Error(err)
			}
			p.say(p.b, "one", 0)
		}, ErrHeldBack, "was removed"},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPair(t)
			done := p.try(20 * time.Second)
			c.report(p)
			if err := <-done; !errors.Is(err, c.kind) || !strings.Contains(err.Error(), c.text) {
				t.Errorf("got %v", err)
			}
			if got := p.runs(p.b); got != "one" {
				t.Errorf("the second host got %q", got)
			}
			if name == "removed" {
				return
			}
			if got := p.runs(p.a); got != "one" {
				t.Errorf("the first host stays on %q", got)
			}
		})
	}
}

func TestTrialIgnoresTroubleEverywhere(t *testing.T) {
	p := newPair(t)
	done := p.try(300 * time.Millisecond)
	p.say(p.b, "one", 95) // a backend is down
	p.say(p.a, "two", 100)
	if err := <-done; err != nil {
		t.Error(err)
	}
}

func TestTrialNeedsSomeoneToProtect(t *testing.T) {
	p := newPair(t)
	quick := func(body string) error {
		return p.service.Try(t.Context(), Trial{ByGroup: map[string][]byte{"default": []byte(body)}, Accept: time.Nanosecond})
	}
	if err := quick("one"); err != nil {
		t.Errorf("nothing new: %v", err)
	}
	p.report(p.b, link.Report{Config: newOffer([]byte("one")).version}) // its proxy is down
	if err := quick("two"); err != nil {
		t.Errorf("one working host: %v", err)
	}
	if s := p.service.current(store.Host{Group: "default"}); string(s.body) != "one" {
		t.Errorf("Try alone changed what everyone runs to %q", s.body)
	}
}
