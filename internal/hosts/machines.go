package hosts

// How busy the computers of the other hosts are.

import "github.com/roobir/f12/internal/machine"

// Machines returns how the computers of the connected hosts are doing, by the name of the host.
func (s *Service) Machines() map[string]machine.Health {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]machine.Health{}
	for _, st := range s.state {
		if st.online() && st.report != nil && st.report.Machine != nil {
			out[st.host.Name] = *st.report.Machine
		}
	}
	return out
}
