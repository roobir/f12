package hosts

// How much one host can send at once. A host that was taken over must not fill the memory of the control host.

import (
	"net/http"
	"time"

	"github.com/roobir/f12/internal/store"
)

const (
	atOnce   = 4 // a host needs three: its report, firewall events and requests
	sendTime = 2 * time.Minute
)

// few lets the other requests of the same host wait, before anything of them is read.
func (s *Service) few(next func(http.ResponseWriter, *http.Request, *store.Host)) func(http.ResponseWriter, *http.Request, *store.Host) {
	return func(w http.ResponseWriter, r *http.Request, h *store.Host) {
		s.mu.Lock()
		st := s.state[h.ID]
		if st == nil { // it was removed a moment ago
			s.mu.Unlock()
			http.Error(w, "this host was removed", http.StatusForbidden)
			return
		}
		if st.busy == nil {
			st.busy = make(chan struct{}, atOnce)
		}
		busy := st.busy
		s.mu.Unlock()
		select {
		case busy <- struct{}{}:
			defer func() { <-busy }()
		case <-r.Context().Done():
			return
		}
		// A connection that died in the middle of a report must not keep its place.
		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(sendTime))
		next(w, r, h)
	}
}
