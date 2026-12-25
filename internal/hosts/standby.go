package hosts

// Taking hosts out of service and back.

import (
	"context"
	"errors"

	"github.com/roobir/f12/internal/store"
)

// Local is the ID of the control host itself, when it carries traffic.
const Local = "local"

// ErrLastHost means that nobody would be left for the visitors.
var ErrLastHost = errors.New("no other host of this group is ready to take over, so this one has to stay in service")

// OnStandby reports what the administrator chose for a host.
func (s *Service) OnStandby(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.standby[id]
}

// SetStandby takes the host with this ID out of service, or back. All are the hosts that carry traffic. A host
// follows with its next report.
func (s *Service) SetStandby(ctx context.Context, all []View, id string, on bool) (name string, err error) {
	group, found := "", false
	for _, h := range all {
		if h.ID == id {
			name, group, found = h.Name, h.Group, true
		}
	}
	if !found {
		return "", store.ErrNotFound
	}
	if on && !covered(all, id, group) {
		return "", ErrLastHost
	}
	if err := s.store.SetStandby(ctx, id, on); err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if on {
		s.standby[id] = true
	} else {
		delete(s.standby, id)
	}
	return name, nil
}

// covered reports whether another host can serve the same sites.
func covered(all []View, id, group string) bool {
	for _, h := range all {
		if h.ID != id && h.Group == group && h.Online && h.EngineUp && !h.Standby && h.State == Current {
			return true
		}
	}
	return false
}
