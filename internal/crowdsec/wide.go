package crowdsec

// How much of the internet one server can shut out. A mistake there, or somebody who took it over, must not take every site away
// from everybody.

import (
	"cmp"
	"maps"
	"net/netip"
	"slices"
)

// family is what counts for one version of the protocol. Ranges up to the size of small are too little to add up.
type family struct {
	widest, small int   // bits of a prefix
	most          int64 // how many of the small ones together, a quarter of all addresses in use
}

var (
	ipv4 = family{widest: 8, small: 24, most: 1 << (24 - 2)}
	ipv6 = family{widest: 16, small: 48, most: 1 << (48 - 3 - 2)} // all public addresses start with the same three bits
)

// mapped is where IPv6 has room for the addresses of IPv4. A network with any of them could be all of IPv4 in disguise.
var mapped = netip.MustParseAddr("::ffff:0:0")

func disguised(p netip.Prefix) bool { return p.Addr().Is4In6() || p.Contains(mapped) }

// leftOut returns the networks that F12 does not block: those that are too wide, and the widest of the others when all together are
// too much. Networks within others count as well, so this errs on the side of open sites.
func (s *Service) leftOut() map[netip.Prefix]bool {
	wide := map[netip.Prefix]bool{}
	for _, e := range s.entries {
		if f := familyOf(e.network); e.network.Bits() < f.small || disguised(e.network) {
			wide[e.network] = true
		}
	}
	sum4, sum6 := int64(0), int64(0)
	narrowFirst := func(a, b netip.Prefix) int {
		return cmp.Or(cmp.Compare(b.Bits(), a.Bits()), a.Addr().Compare(b.Addr()))
	}
	for _, p := range slices.SortedFunc(maps.Keys(wide), narrowFirst) {
		f, sum := familyOf(p), &sum6
		if p.Addr().Is4() {
			sum = &sum4
		}
		if p.Bits() < f.widest || disguised(p) {
			continue
		}
		if size := int64(1) << (f.small - p.Bits()); *sum+size <= f.most {
			*sum += size
			delete(wide, p)
		}
	}
	return wide
}

func familyOf(p netip.Prefix) family {
	if p.Addr().Is4() {
		return ipv4
	}
	return ipv6
}
