package crowdsec

// The blocks that F12 carries out, and what an answer of the server changes.

import (
	"log/slog"
	"net/netip"
	"time"
	"unique"

	"github.com/roobir/f12/internal/blocklist"
)

// take applies the news and reports whether it changed anything.
func (s *Service) take(n *news, all bool, now time.Time) (changed bool) {
	gone := map[int64]bool{} // also blocks that came and went since the last answer
	if all {
		clear(s.entries)
		changed = true
	} else {
		for _, id := range n.Deleted {
			gone[id] = true
			if e, ok := s.entries[id]; ok {
				delete(s.entries, id)
				changed = changed || e.until > now.Unix() // the others end without being told
			}
		}
	}
	for id, e := range s.entries {
		if e.until <= now.Unix() {
			delete(s.entries, id)
		}
	}
	full := n.More
	for _, d := range n.New {
		if network, until, ok := d.block(now); ok && until > now.Unix() && !gone[d.ID] {
			e, known := s.entries[d.ID]
			if !known && len(s.entries) >= maxEntries {
				full = true
				continue
			}
			if !known || until > e.until+rounding {
				s.entries[d.ID], changed = entry{network, until, unique.Make(Reason{short(d.Origin), short(d.Scenario)})}, true
			}
		}
	}
	if full && !s.full {
		slog.Warn("CrowdSec has more blocks than F12 takes; the others are left out", "most", maxEntries)
	}
	s.full = full || s.full && !all // after a while without a place, the next complete answer tells
	return changed
}

func (s *Service) list(leftOut map[netip.Prefix]bool) blocklist.List {
	out := blocklist.List{}
	for _, e := range s.entries {
		if !leftOut[e.network] {
			out.Add(e.network, e.until)
		}
	}
	if len(leftOut) > 0 && s.wide == 0 {
		slog.Warn("CrowdSec blocks ranges that are too wide; F12 leaves them out", "ranges", len(leftOut))
	}
	s.wide = len(leftOut)
	return out
}
