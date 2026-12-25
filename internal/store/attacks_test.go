package store

// Limits and filters of firewall events.

import (
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/waf/attack"
)

func TestAttacks(t *testing.T) {
	s, now := open(t, t.TempDir()), time.Now().UnixMilli()
	old := now - (keepAttacksFor + time.Hour).Milliseconds()
	add := func(node string, events ...attack.Event) {
		t.Helper()
		if err := s.AddAttacks(t.Context(), node, events); err != nil {
			t.Fatal(err)
		}
	}
	add("", attack.Event{At: old, Site: "a"})
	add("edge", attack.Event{At: now, Site: "a", Blocked: true, Rules: []attack.Rule{{ID: 942100, Target: "ARGS:q"}}}, attack.Event{At: now, Site: "b", Dropped: 3})
	yes := true
	for _, c := range []struct {
		what string
		f    AttackFilter
		want int
	}{{"everything recent", AttackFilter{Limit: 10}, 2}, {"one site", AttackFilter{Site: "b", Limit: 10}, 1}, {"blocked", AttackFilter{Blocked: &yes, Limit: 10}, 1}, {"one page", AttackFilter{Limit: 1}, 1}} {
		if got, err := s.Attacks(t.Context(), c.f); err != nil || len(got) != c.want {
			t.Errorf("%s: %d events, %v", c.what, len(got), err)
		}
	}
	first, err := s.Attacks(t.Context(), AttackFilter{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	next, err := s.Attacks(t.Context(), AttackFilter{Limit: 1, Before: first[0].ID})
	if err != nil || len(next) != 1 || next[0].Node != "edge" || next[0].Rules[0].Target != "ARGS:q" {
		t.Errorf("the next page: %+v %v", next, err)
	}
	counts, err := s.AttackCounts(t.Context(), time.Now().Add(-time.Hour))
	if err != nil || len(counts) != 2 || counts[0] != (AttackCount{Site: "a", Blocked: 1}) || counts[1] != (AttackCount{Site: "b", Learned: 1, Dropped: 3}) {
		t.Errorf("counts: %+v %v", counts, err)
	}
}

func TestAFloodDoesNotFillTheDisk(t *testing.T) {
	s := open(t, t.TempDir())
	const limit = 1 << 20
	events := make([]attack.Event, 100)
	for i := range events {
		events[i] = attack.Event{At: time.Now().UnixMilli(), Site: "s", Path: strings.Repeat("x", 2000)}
	}
	for range 20 { // about 4 MB
		if err := s.AddAttacks(t.Context(), "", events); err != nil {
			t.Fatal(err)
		}
		if err := inTx(t.Context(), s.events, func(tx *txn) error { return trimAttacks(t.Context(), tx, limit) }); err != nil {
			t.Fatal(err)
		}
	}
	var pages int64
	if s.events.postgres {
		// frees space some time later
	} else if err := s.events.QueryRow(`SELECT page_count * 4096 FROM pragma_page_count`).Scan(&pages); err != nil || pages > 2*limit {
		t.Errorf("the file grew to %d bytes, %v", pages, err)
	}
	if left, err := s.Attacks(t.Context(), AttackFilter{Limit: 1000}); err != nil || len(left) < 100 {
		t.Errorf("only %d events are left, %v", len(left), err)
	}
}
