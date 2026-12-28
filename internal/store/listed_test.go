package store

import (
	"errors"
	"testing"
	"time"
)

func TestListed(t *testing.T) {
	s, now := open(t, t.TempDir()), time.Now().UnixMilli()
	add := func(l ...Listed) {
		t.Helper()
		if err := s.AddListed(t.Context(), l); err != nil {
			t.Fatal(err)
		}
	}
	const id = "1b4e28ba-2fa1-41d2-883f-0016d3cca427"
	day := (24 * time.Hour).Milliseconds()
	add(Listed{Site: "a", Client: "192.0.2.1", Watched: 7, First: now - 2*day, Last: now - 2*day, Network: "192.0.2.1/32", Scenario: "before", Requests: []ListedRequest{{At: 1, Request: id}}},
		Listed{Site: "a", Client: "192.0.2.1", Blocked: 3, First: now - 5, Last: now, Network: "192.0.2.0/24", Scenario: "now", Requests: []ListedRequest{{At: 3}, {At: 2}}},
		Listed{Site: "b", Client: "192.0.2.2", Blocked: 1, First: now - 9, Last: now - 9},
		Listed{Site: "old", Client: "192.0.2.3", Blocked: 1, Last: now - 31*day})
	add(Listed{Site: "a", Client: "192.0.2.1", Blocked: 1, First: now, Last: now}) // no reason, as the list has changed
	got, err := s.ListedVisitors(t.Context(), ListedFilter{Limit: 10})
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if l := got[0]; l.Client != "192.0.2.1" || l.Blocked != 4 || l.Watched != 7 || l.First != now-2*day || l.Last != now || l.Scenario != "now" || l.Network != "192.0.2.0/24" {
		t.Errorf("%+v", l)
	}
	if next, err := s.ListedVisitors(t.Context(), ListedFilter{Limit: 1, Offset: 1}); err != nil || len(next) != 1 || next[0].Site != "b" {
		t.Errorf("the next page: %+v %v", next, err)
	}
	if r, err := s.ListedRequests(t.Context(), "a", "192.0.2.1", 10); err != nil || len(r) != 3 || r[0].At != 3 || r[2].Request != id {
		t.Errorf("%+v %v", r, err)
	}
	if l, err := s.ListedByRequest(t.Context(), id); err != nil || l.Blocked != 4 {
		t.Errorf("%+v %v", l, err)
	}
	if _, err := s.ListedByRequest(t.Context(), "2"+id[1:]); !errors.Is(err, ErrNotFound) {
		t.Errorf("an unknown request: %v", err)
	}
	if c, err := s.ListedCounts(t.Context(), time.Now().Add(-24*time.Hour)); err != nil || c.Addresses != 2 || len(c.Sites) != 2 || c.Sites[0] != (ListedCount{"a", 4, 0}) {
		t.Errorf("%+v %v", c, err)
	}
}
