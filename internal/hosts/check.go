package hosts

// Asking the other hosts which certificates they show. They answer with their next reports, and only
// while someone looks at a certificate.

import (
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/served"
	"github.com/roobir/f12/internal/store"
)

// askFor is how long a question stays open after the last look at the page.
const askFor = 15 * time.Second

// maxFingerprint is the length of a SHA-256 with colons.
const maxFingerprint = 95

// Shown is what a host said about the names it was asked for.
type Shown struct {
	Host  string
	Group string
	// Names has the fingerprint for each name; one without an answer is missing.
	Names map[string]string
}

// question holds the names that hosts of a group look at, and until when.
type question struct {
	names []string
	until time.Time
}

// Check asks the hosts of each group for the certificates of some names, and returns what they
// have said so far.
func (s *Service) Check(names map[string][]string) []Shown {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.questions = map[string]question{}
	for group, list := range names {
		s.questions[group] = question{list[:min(len(list), served.MaxNames)], time.Now().Add(askFor)}
	}
	out := []Shown{}
	for _, st := range s.state {
		wanted := s.asked(&st.host)
		if len(wanted) == 0 || !st.online() || st.report == nil {
			continue
		}
		x := Shown{Host: st.host.Name, Group: st.host.Group, Names: map[string]string{}}
		for _, n := range wanted {
			if found, ok := st.report.Served[n]; ok {
				x.Names[n] = clip(found, maxFingerprint)
			}
		}
		out = append(out, x)
	}
	slices.SortFunc(out, func(a, b Shown) int { return strings.Compare(a.Host, b.Host) })
	return out
}

// asked returns the open question for a host. The caller holds s.mu.
func (s *Service) asked(h *store.Host) []string {
	q := s.questions[h.Group]
	if time.Now().After(q.until) {
		return nil
	}
	return q.names
}
