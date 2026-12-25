package hosts

// Who may go on standby, and how a host hears about it.

import (
	"errors"
	"testing"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
)

func TestStandby(t *testing.T) {
	p := newPair(t)
	list := func() []View {
		t.Helper()
		out, err := p.service.List(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	set := func(id string, on bool) error {
		_, err := p.service.SetStandby(t.Context(), list(), id, on)
		return err
	}
	a, b := list()[0], list()[1]
	if err := errors.Join(set(a.ID, true), set(a.ID, true)); err != nil {
		t.Fatal(err)
	}
	if err := set(b.ID, true); !errors.Is(err, ErrLastHost) {
		t.Errorf("nobody is left: %v", err)
	}
	if err := set("none", true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an unknown host: %v", err)
	}
	report := link.Report{EngineUp: true, Standby: true, Config: newOffer([]byte("one")).version, Shared: &link.Shared{Address: "192.0.2.9"}}
	if reply := p.report(p.a, report); reply.Standby == nil || !*reply.Standby {
		t.Error("the host does not hear that it is on standby")
	}
	if reply := p.report(p.b, link.Report{EngineUp: true}); reply.Standby == nil || *reply.Standby {
		t.Error("the other host has to stay in service")
	}
	if v := list()[0]; !v.Standby || !v.Away || v.Shared == nil || v.Shared.Here {
		t.Errorf("shown as %+v", v)
	}
	again, err := New(t.Context(), p.service.store)
	if err != nil || !again.OnStandby(a.ID) {
		t.Errorf("a restart forgot the choice: %v", err)
	}
	if err := set(a.ID, false); err != nil || p.service.OnStandby(a.ID) {
		t.Errorf("back in service: %v", err)
	}
}
