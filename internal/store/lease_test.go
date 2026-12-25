package store

// Taking turns with real clocks, only faster ones.

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/store/pgtest"
)

func TestOneAfterTheOther(t *testing.T) {
	pgtest.Need(t)
	dir := t.TempDir()
	first, stop, _ := start(t, member(t, dir, "one"))
	a := next(t, first)
	second, _, _ := start(t, member(t, dir, "two"))
	addUser(t, a.Store, "anna", RoleAdmin)
	select {
	case <-second:
		t.Fatal("two active hosts")
	case <-time.After(7 * time.Second): // longer than a lease
	}
	stop()
	began := time.Now()
	b := next(t, second)
	if took := time.Since(began); took > 4*time.Second {
		t.Errorf("handing over took %s", took)
	}
	if u, err := b.UserByName(t.Context(), "anna"); err != nil || u.Name != "anna" {
		t.Errorf("after taking over: %+v %v", u, err)
	}
	if list, err := b.ControlHosts(t.Context()); err != nil || len(list) != 2 || !slices.ContainsFunc(list, func(h ControlHost) bool { return h.Name == "two" && h.Active }) {
		t.Errorf("hosts: %+v %v", list, err)
	}
}

// A host that was frozen wakes up and still believes it is active.
func TestAFrozenHostCannotWrite(t *testing.T) {
	pgtest.Need(t)
	dir := t.TempDir()
	frozen := member(t, dir, "one")
	frozen.pace.renew, frozen.pace.giveUp = time.Hour, 2*time.Hour
	turns, _, _ := start(t, frozen)
	a := next(t, turns)
	second, _, _ := start(t, member(t, dir, "two"))
	b := next(t, second)
	if a.ctx.Err() != nil {
		t.Fatal("the first host noticed; this test proves nothing")
	}
	if err := a.Audit(t.Context(), "a", "", "x", ""); !errors.Is(err, ErrNotActive) {
		t.Errorf("one change: %v", err)
	}
	if err := a.SetRole(t.Context(), "x", "reader"); !errors.Is(err, ErrNotActive) {
		t.Errorf("a transaction: %v", err)
	}
	if err := a.AddAttacks(t.Context(), "", nil); !errors.Is(err, ErrNotActive) {
		t.Errorf("events: %v", err)
	}
	if err := b.Audit(t.Context(), "b", "", "y", ""); err != nil {
		t.Errorf("the active host: %v", err)
	}
	beside, err := OpenBeside(t.Context(), b.server(t, dir), box(t, 'a'))
	if err != nil {
		t.Fatal(err)
	}
	defer beside.Close()
	if err := beside.Audit(t.Context(), "command line", "", "z", ""); err != nil {
		t.Errorf("the command line: %v", err)
	}
}

func TestOtherKeysAndNewerSchemas(t *testing.T) {
	pgtest.Need(t)
	dir := t.TempDir()
	p := turn{}.server(t, dir)
	if _, err := OpenBeside(t.Context(), p, box(t, 'a')); err == nil || !strings.Contains(err.Error(), "start it first") {
		t.Errorf("an empty database: %v", err)
	}
	c := member(t, dir, "one")
	turns, stop, _ := start(t, c)
	s := next(t, turns)
	if _, err := OpenBeside(t.Context(), p, box(t, 'b')); err == nil || !strings.Contains(err.Error(), "encryption key") {
		t.Errorf("another key: %v", err)
	}
	if _, err := s.db.ExecContext(t.Context(), `UPDATE schema_info SET version = 99, min_reader = 99`); err != nil {
		t.Fatal(err)
	}
	stop()
	if err := member(t, dir, "two").Lead(t.Context(), func(context.Context, *Store) error { return nil }); !errors.Is(err, ErrTooNew) {
		t.Errorf("a newer schema: %v", err)
	}
}
