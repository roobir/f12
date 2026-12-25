package hosts

// The list of blocked addresses for the other hosts.

import (
	"net/http"

	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/store"
)

// OfferBlocklist replaces the list of blocked addresses on every host.
func (s *Service) OfferBlocklist(l blocklist.List) {
	next := newOffer(l.Encode())
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.blocks.version != next.version {
		s.blocks = next
		s.offered.wake()
	}
}

func (s *Service) blocked(w http.ResponseWriter, r *http.Request, h *store.Host) {
	s.handOut(w, r, h, func() offer { return s.blocks })
}
