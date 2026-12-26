package hosts

// Firewall events and requests of visitors that other hosts send in.

import (
	"encoding/json"
	"net/http"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

const maxAttacks = 8 << 20

func (s *Service) attacks(w http.ResponseWriter, r *http.Request, h *store.Host) {
	var in link.Attacks
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAttacks)).Decode(&in); err != nil || len(in.Events) > attack.MaxBatch {
		http.Error(w, "unreadable events", http.StatusBadRequest)
		return
	}
	for i := range in.Events {
		in.Events[i] = in.Events[i].Limited() // a host that was taken over must not fill the disk
	}
	if err := s.store.AddAttacks(r.Context(), h.Name, in.Events); err != nil {
		failed(w, "store firewall events", err)
		return
	}
	answer(w, struct{}{})
}

func (s *Service) requests(w http.ResponseWriter, r *http.Request, h *store.Host) {
	var in link.Requests
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAttacks)).Decode(&in); err != nil || len(in.Requests) > access.MaxBatch {
		http.Error(w, "unreadable requests", http.StatusBadRequest)
		return
	}
	for i := range in.Requests {
		in.Requests[i] = in.Requests[i].Limited()
	}
	in.Dropped = max(0, in.Dropped)
	if s.Requests != nil {
		s.Requests(h.Name, in)
	}
	answer(w, struct{}{})
}
