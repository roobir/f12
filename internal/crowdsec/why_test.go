package crowdsec

import (
	"net/netip"
	"testing"
)

func TestTheClosestReasonCounts(t *testing.T) {
	l := newLAPI(t)
	l.full = `{"new":[` + ban("1", "192.0.2.0/24", "Range", "1h") + `,{"id":2,"origin":"cscli","scenario":"by hand","type":"ban","scope":"Ip","value":"192.0.2.7","duration":"2h"},` +
		ban("3", "2001:db8::/32", "Range", "1h") + `]}`
	f := follow(l)
	f.step(t.Context())
	for address, want := range map[string]Listing{
		"192.0.2.7":        {Reason{"cscli", "by hand"}, netip.MustParsePrefix("192.0.2.7/32"), 0},
		"::ffff:192.0.2.8": {Reason{"CAPI", "x"}, netip.MustParsePrefix("192.0.2.0/24"), 0},
		"2001:db8::1%eth0": {Reason{"CAPI", "x"}, netip.MustParsePrefix("2001:db8::/32"), 0},
		"198.51.100.1":     {},
	} {
		got, ok := f.Lookup(netip.MustParseAddr(address))
		if got.Until = 0; got != want || ok != want.Network.IsValid() {
			t.Errorf("%s: %+v %v", address, got, ok)
		}
	}
	f.server = nil
	f.step(t.Context())
	if got, ok := f.Lookup(netip.MustParseAddr("192.0.2.7")); ok {
		t.Errorf("switched off: %+v", got)
	}
}
