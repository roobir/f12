package crowdsec

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"
)

func TestAServerCannotShutOutTheInternet(t *testing.T) {
	l := newLAPI(t)
	l.full = `{"new":[` + strings.Join([]string{ban("1", "0.0.0.0/1", "Range", "1h0m0s"), ban("2", "128.0.0.0/1", "Range", "1h0m0s"),
		ban("3", "::/1", "Range", "1h0m0s"), ban("4", "192.0.2.1", "Ip", "1h0m0s"), ban("5", "10.0.0.0/8", "Range", "1h0m0s"), ban("6", "2001::/16", "Range", "1h0m0s"),
		ban("7", "::ffff:0:0/96", "Range", "1h0m0s"), ban("8", "::ffff:192.0.2.0/120", "Range", "1h0m0s"), ban("9", "::/16", "Range", "1h0m0s")}, ",") + `]}`
	f := follow(l)
	f.step(t.Context())
	f.want(t, "wide ranges", 1, "10.0.0.0/8 192.0.2.1/32 2001::/16")
	if s := f.Status(); s.Wide != 6 || s.Addresses != 3 {
		t.Errorf("status %+v", s)
	}
	if _, listed := f.Lookup(netip.MustParseAddr("203.0.113.1")); listed {
		t.Error("an address counts as listed although F12 does not block it")
	}

	all := []string{ban("999", "192.0.2.1", "Ip", "1h0m0s"), ban("998", "198.51.100.0/22", "Range", "1h0m0s")}
	for i := range 200 { // almost everything, in pieces that are allowed one by one
		all = append(all, ban(fmt.Sprint(i+1), fmt.Sprintf("%d.0.0.0/8", i+1), "Range", "1h0m0s"))
	}
	l.full, f.fullAt = `{"new":[`+strings.Join(all, ",")+`]}`, f.fullAt.Add(-2*allEvery)
	f.step(t.Context())
	got, covered := strings.Fields(f.got[len(f.got)-1]), 0.0
	for _, one := range got {
		p := netip.MustParsePrefix(one)
		covered += 1 / float64(uint64(1)<<p.Bits())
	}
	if last := f.got[len(f.got)-1]; covered > 0.25 || covered < 0.2 || !strings.Contains(last, "192.0.2.1/32") || !strings.Contains(last, "198.51.100.0/22") {
		t.Errorf("%.2f of the internet is shut out by %d ranges", covered, len(got))
	}
	for address, want := range map[string]bool{"198.51.100.7": true, "1.2.3.4": true, "150.2.3.4": false} {
		if _, listed := f.Lookup(netip.MustParseAddr(address)); listed != want {
			t.Errorf("%s is listed: %v", address, listed)
		}
	}
	if s := f.Status(); s.Wide != 200-63 {
		t.Errorf("%d are too wide", s.Wide)
	}
}
