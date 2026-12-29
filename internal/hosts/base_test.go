package hosts

import (
	"errors"
	"testing"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
)

func TestCommandsForTheSystemAreSaidOnce(t *testing.T) {
	p := newPair(t)
	list, err := p.service.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p.report(p.a, link.Report{EngineUp: true})
	if _, err := p.service.Tend(list[0].ID, base.Restart); !errors.Is(err, ErrNoHelper) {
		t.Errorf("a host without a helper: %v", err)
	}
	if _, err := p.service.Tend("none", base.Restart); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an unknown host: %v", err)
	}
	with := link.Report{EngineUp: true, Base: &base.Status{System: "Debian", Packages: []base.Package{{Name: "libc6", Security: true}}}}
	p.report(p.a, with)
	if _, err := p.service.Tend(list[0].ID, base.Restart); err != nil {
		t.Fatal(err)
	}
	if reply := p.report(p.b, with); reply.Base != "" {
		t.Errorf("another host got it: %q", reply.Base)
	}
	if first, second := p.report(p.a, with).Base, p.report(p.a, with).Base; first != base.Restart || second != "" {
		t.Errorf("said %q, then %q", first, second)
	}
	if list, err = p.service.List(t.Context()); err != nil || list[0].Base == nil || list[0].Base.Security() != 1 {
		t.Errorf("shown as %+v %v", list[0].Base, err)
	}
}
