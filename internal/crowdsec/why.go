package crowdsec

// Why an address is listed. Only this host knows: the others, which may be older, get the addresses alone.

import (
	"net/netip"
	"strings"
	"time"
	"unique"
)

// Reason is what CrowdSec says about a decision. Many decisions share few reasons, so each is kept once.
type Reason struct {
	Origin   string `json:"origin"`   // who decided, such as CAPI for the community
	Scenario string `json:"scenario"` // what the address did, or the text of who added it by hand
}

// short keeps texts that somebody else wrote from filling the memory.
func short(s string) string { return strings.ToValidUTF8(s[:min(len(s), 200)], "") }

// Listing is a decision about an address.
type Listing struct {
	Reason
	Network netip.Prefix `json:"network"` // often the address alone
	Until   int64        `json:"until"`
}

type known struct {
	until int64
	why   unique.Handle[Reason]
}

// remember keeps the reasons where Lookup finds them.
func (s *Service) remember(leftOut map[netip.Prefix]bool) {
	next := make(map[netip.Prefix]known, len(s.entries))
	for _, e := range s.entries {
		if !leftOut[e.network] && e.until > next[e.network].until { // the longest block of a network counts, as in the list
			next[e.network] = known{e.until, e.why}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reasons = next
}

// Lookup returns the decision about an address: the one that is closest to it.
func (s *Service) Lookup(a netip.Addr) (Listing, bool) {
	a = a.Unmap().WithZone("")
	now := time.Now().Unix()
	s.mu.Lock()
	defer s.mu.Unlock()
	for bits := a.BitLen(); bits > 0; bits-- {
		p, err := a.Prefix(bits)
		if err != nil {
			break
		}
		if k, ok := s.reasons[p]; ok && k.until > now {
			return Listing{k.why.Value(), p, k.until}, true
		}
	}
	return Listing{}, false
}
