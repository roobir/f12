package crowdsec

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestReadNews(t *testing.T) {
	n, err := readNews(strings.NewReader(`{"links":{"a":[1]},"deleted":[{"id":7,"value":"x"}],"new":[` + ban("1", "192.0.2.1", "Ip", "1h") + `]}`))
	if err != nil || len(n.New) != 1 || n.New[0].Value != "192.0.2.1" || len(n.Deleted) != 1 || n.Deleted[0] != 7 || n.More {
		t.Errorf("%+v %v", n, err)
	}
	if n, err := readNews(strings.NewReader(`{"new":null,"deleted":null}`)); err != nil || len(n.New)+len(n.Deleted) != 0 {
		t.Errorf("nothing new: %+v %v", n, err)
	}
	for _, bad := range []string{``, `[]`, `<html>`, `{"new":5}`, `{"new":{}}`, `{"new":[5]}`, `{"new":[`, `{"new":[]`, `{"deleted":["a"]}`} {
		if _, err := readNews(strings.NewReader(bad)); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

// many makes decisions about different addresses.
func many(from, n int) string {
	var b strings.Builder
	for i := from; i < from+n; i++ {
		fmt.Fprintf(&b, `%s{"id":%d,"origin":"CAPI","scenario":"x","type":"ban","scope":"ip","value":"10.%d.%d.%d","duration":"9h"}`, map[bool]string{true: ","}[i > from], i+1, i>>16, i>>8&255, i&255)
	}
	return b.String()
}

func TestAServerCannotFillTheMemory(t *testing.T) {
	l := newLAPI(t)
	l.full = `{"new":[` + many(0, maxEntries+5) + `]}`
	f := follow(l)
	f.step(t.Context())
	if s := f.Status(); len(f.entries) != maxEntries || !s.Full || !s.Connected {
		t.Fatalf("%d entries, %+v", len(f.entries), s)
	}
	l.delta = `{"new":[` + many(maxEntries+10, 20) + `]}`
	f.step(t.Context())
	if len(f.entries) != maxEntries || !f.Status().Full {
		t.Errorf("%d entries after news", len(f.entries))
	}
	l.delta = `{"deleted":[{"id":1}],"new":[` + many(maxEntries+40, 1) + `]}`
	f.step(t.Context())
	if _, there := f.entries[maxEntries+41]; len(f.entries) != maxEntries || !there {
		t.Error("a free place was not used")
	}
	l.delta = `{"deleted":[` + strings.TrimSuffix(strings.Repeat(`{"id":0},`, maxEntries+1), ",") + `]}`
	f.step(t.Context())
	if !f.fullAt.IsZero() {
		t.Error("after too many ends, the next look is not complete")
	}
	l.full = `{"new":[` + many(0, 3) + `]}`
	f.fullAt = time.Time{}
	f.step(t.Context())
	if s := f.Status(); s.Full || s.Addresses != 3 {
		t.Errorf("fewer again: %+v", s)
	}
}
