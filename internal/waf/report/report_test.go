package report

// Grouping events into findings.

import (
	"fmt"
	"testing"

	"github.com/roobir/f12/internal/waf/attack"
)

func seen(at int64, client, path string, rules ...attack.Rule) attack.Event {
	return attack.Event{At: at, Client: client, Path: path, Method: "POST", Rules: rules}
}

var (
	sql  = attack.Rule{ID: 942100, Message: "SQL", Target: "ARGS_POST:note", Value: "select"}
	host = attack.Rule{ID: 920350, Message: "Host is an address", Target: "REQUEST_HEADERS:Host"}
	sum  = attack.Rule{ID: 200002, Message: "Body"}
)

func TestGroups(t *testing.T) {
	b := New()
	b.Add(seen(30, "203.0.113.1", "/notes", sql))
	b.Add(seen(20, "192.168.1.4", "/notes", sql, host, sql))
	b.Add(seen(10, "203.0.113.9", "/.env", host))
	r := b.Report()
	if r.Requests != 3 || r.Visitors != 3 || r.First != 10 || r.Last != 30 || len(r.Groups) != 3 {
		t.Fatalf("%+v", r)
	}
	g := r.Groups[0]
	if g.RuleID != 942100 || g.Requests != 2 || g.Visitors != 2 || !g.Local || g.First != 20 || g.Last != 30 || g.Path != "/notes" || g.PathKind != "exact" || g.Fixed {
		t.Errorf("%+v", g)
	}
	if len(r.Kinds) != 3 {
		t.Errorf("requests are told apart by what matched: %+v", r.Kinds)
	}
}

func TestPagesOfAFolderAreTakenTogether(t *testing.T) {
	b := New()
	for i := range 8 {
		b.Add(seen(int64(100-i), "192.168.1.4", fmt.Sprintf("/photos/%d", i), sql))
		b.Add(seen(int64(100-i), "203.0.113.1", fmt.Sprintf("/probe%d", i), sql)) // the start of all paths is no folder
	}
	r := b.Report()
	if len(r.Groups) != 9 {
		t.Fatalf("%d groups", len(r.Groups))
	}
	if g := r.Groups[0]; g.PathKind != "prefix" || g.Path != "/photos/" || g.Requests != 8 || g.Visitors != 1 {
		t.Errorf("%+v", g)
	}
	if r.Kinds[0].Requests != 8 {
		t.Errorf("%+v", r.Kinds)
	}
}

func TestFloodStaysSmall(t *testing.T) {
	b := New()
	for i := range maxTracked + 50 {
		b.Add(seen(1, "203.0.113.1", fmt.Sprintf("/%d", i), sum))
	}
	r := b.Report()
	if len(r.Groups) != maxGroups || r.Hidden != maxTracked-maxGroups || r.Requests != maxTracked+50 || len(r.Kinds) > maxKinds {
		t.Errorf("%d groups, %d hidden, %d requests, %d kinds", len(r.Groups), r.Hidden, r.Requests, len(r.Kinds))
	}
}

func TestWhatCannotBeAllowed(t *testing.T) {
	b := New()
	b.Add(seen(1, "203.0.113.1", "/a b", sql))
	b.Add(seen(1, "203.0.113.1", "/a", attack.Rule{ID: 911100, Target: `ARGS:"x`}))
	for _, g := range b.Report().Groups {
		if !g.Fixed {
			t.Errorf("an exception for this would be refused later: %+v", g)
		}
	}
}
