package listed

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

func tracker(t *testing.T) (*Tracker, *store.Store) {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat("a", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), t.TempDir(), box)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st, func(a netip.Addr) (crowdsec.Listing, bool) {
		p, _ := a.Prefix(24)
		return crowdsec.Listing{Reason: crowdsec.Reason{Origin: "CAPI", Scenario: "http:scan"}, Network: p}, true
	}), st
}

func TestRequestsBecomeOneLineForEachAddressAndSite(t *testing.T) {
	k, st := tracker(t)
	now := time.Now().UnixMilli()
	ask := func(client, site, id string, blocked bool) access.Request {
		return access.Request{At: now, Client: client, Listed: site, Request: id, Path: "/" + strings.Repeat("x", 900), Blocked: blocked}
	}
	all := []access.Request{{At: now, Client: "192.0.2.9"}} // not listed
	for range 40 {
		all = append(all, ask("192.0.2.1", "a", "1b4e28ba-2fa1-41d2-883f-0016d3cca427", true))
	}
	k.Add("", append(all, ask("192.0.2.1", "b", "", true)))
	k.Add("edge", []access.Request{ask("::ffff:192.0.2.1", "a", "", false), ask("no address\x00", "a", "", false)})
	k.flush(t.Context())
	k.Add("", []access.Request{ask("192.0.2.1", "a", "", true)})
	k.flush(t.Context())
	got, err := st.ListedVisitors(t.Context(), store.ListedFilter{Site: "a", Limit: 10})
	if err != nil || len(got) != 1 || got[0].Blocked != 41 || got[0].Watched != 1 || got[0].Network != "192.0.2.0/24" || got[0].Scenario != "http:scan" {
		t.Fatalf("%+v %v", got, err)
	}
	requests, err := st.ListedRequests(t.Context(), "a", "192.0.2.1", 50)
	if err != nil || len(requests) != store.ListedSamples+1 || len(requests[0].Path) != maxPath {
		t.Errorf("%d requests, %v", len(requests), err)
	}
}

func TestAHostCannotFillTheMemoryOrChooseTheTime(t *testing.T) {
	k, st := tracker(t)
	many := []access.Request{{Listed: "a", Client: "192.0.2.1", At: time.Now().Add(1000 * time.Hour).UnixMilli()}}
	for i := range 2 * maxWaiting {
		many = append(many, access.Request{Listed: "a", Client: netip.AddrFrom4([4]byte{10, byte(i >> 16), byte(i >> 8), byte(i)}).String(), At: time.Now().UnixMilli()})
	}
	k.Add("edge", many)
	if len(k.waiting) != maxWaiting {
		t.Errorf("%d addresses wait", len(k.waiting))
	}
	k.flush(t.Context())
	got, err := st.ListedVisitors(t.Context(), store.ListedFilter{Client: "192.0.2.1", Limit: 1})
	if err != nil || len(got) != 1 || got[0].Last > time.Now().UnixMilli() {
		t.Errorf("%+v %v", got, err)
	}
}
