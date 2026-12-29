package hosts

// Commands for the systems of the other hosts.

import (
	"errors"

	"github.com/roobir/f12/internal/store"
)

// ErrNoHelper means that F12 cannot update the system of a host.
var ErrNoHelper = errors.New("F12 cannot update the system of this host now: it is away, or it has no helper for that")

// Tend asks the helper of a host for something. The host gets it with the answer to its next report.
func (s *Service) Tend(id, command string) (name string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.state[id]
	if st == nil {
		return "", store.ErrNotFound
	}
	if !st.online() || st.report == nil || st.report.Base == nil {
		return st.host.Name, ErrNoHelper
	}
	s.orders[id] = command
	return st.host.Name, nil
}

// order takes the command for a host, so that it is said once. The caller holds s.mu.
func (s *Service) order(id string) string {
	command := s.orders[id]
	delete(s.orders, id)
	return command
}
