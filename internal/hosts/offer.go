package hosts

// Handing out settings and hearing back.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

// Groups lists the groups that have hosts.
func (s *Service) Groups(ctx context.Context) ([]string, error) {
	rows, err := s.store.Hosts(ctx)
	if err != nil {
		return nil, err
	}
	seen, out := map[string]bool{}, []string{}
	for _, h := range rows {
		if !seen[h.Group] {
			seen[h.Group] = true
			out = append(out, h.Group)
		}
	}
	return out, nil
}

func newOffer(body []byte) offer {
	sum := sha256.Sum256(body)
	return offer{hex.EncodeToString(sum[:8]), body}
}

// Offer replaces what every group should run. Hosts that already have it are not disturbed.
func (s *Service) Offer(byGroup map[string][]byte) {
	next := map[string]offer{}
	for group, body := range byGroup {
		next[group] = newOffer(body)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.distrust()
	s.offers, s.trial = next, nil
	s.offered.wake()
}

// distrust marks the hosts that refuse what they should run. The caller holds s.mu.
func (s *Service) distrust() {
	for _, st := range s.state {
		if st.report != nil {
			if v, _ := s.current(st.host).verdict(st.report); v == Rejected {
				st.sound = false // until it accepts something again
			}
		}
	}
}

// Confirm waits until every reachable host runs its offer, or a sound one refuses it. Hosts that
// are away, or do not answer before ctx ends, do not hold up the others: they catch up later and
// the hosts page shows them as behind until then.
func (s *Service) Confirm(ctx context.Context) error {
	for {
		s.mu.Lock()
		reported, waiting := s.reported, ""
		for _, st := range s.state {
			if !st.online() || !st.sound || !st.report.EngineUp {
				continue
			}
			switch v, problem := s.current(st.host).verdict(st.report); v {
			case Rejected:
				s.mu.Unlock()
				return fmt.Errorf("%w: %s: %s", xds.ErrRejected, st.host.Name, problem)
			case Behind:
				waiting = st.host.Name
			}
		}
		s.mu.Unlock()
		if waiting == "" {
			return nil
		}
		select {
		case <-reported:
		case <-ctx.Done():
			slog.Warn("a host has not confirmed the new settings; it will catch up", "host", waiting)
			return nil
		}
	}
}

// config answers as soon as there are other settings than the host has.
func (s *Service) config(w http.ResponseWriter, r *http.Request, h *store.Host) {
	s.handOut(w, r, h, func() offer { return s.current(*h) })
}

// handOut waits for another version than the host has. It calls current while it holds s.mu.
func (s *Service) handOut(w http.ResponseWriter, r *http.Request, h *store.Host, current func() offer) {
	have := r.URL.Query().Get("have")
	enough := time.NewTimer(link.PollFor)
	defer enough.Stop()
	for {
		s.mu.Lock()
		o, offered := current(), s.offered
		s.mu.Unlock()
		if o.version != "" && o.version != have {
			w.Header().Set(link.VersionHeader, o.version)
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(o.body) // the host asks again if it is lost
			return
		}
		select {
		case <-offered:
			if _, err := s.store.Host(r.Context(), h.ID); err != nil {
				w.WriteHeader(http.StatusNoContent) // removed: the next request says so
				return
			}
		case <-enough.C:
			w.WriteHeader(http.StatusNoContent)
			return
		case <-s.done:
			w.WriteHeader(http.StatusNoContent)
			return
		case <-r.Context().Done():
			s.hungUp(h.ID)
			return
		}
	}
}

// hungUp marks a host that closed its connection as gone, without waiting for it to be missed.
func (s *Service) hungUp(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st := s.state[id]; st != nil {
		st.contact = time.Time{}
	}
	s.reported.wake()
}
