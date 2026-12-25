package hosts

import "github.com/roobir/f12/internal/live"

const (
	enoughRequests = 20  // fewer say nothing about a site
	muchWorse      = 0.2 // of all answers; less can be chance
)

// tally adds up what hosts report every second.
type tally struct{ requests, errors float64 }

func (t *tally) add(s live.Site) {
	t.requests += s.PerSecond
	t.errors += s.Errors
}

func (t *tally) rate() float64 { return t.errors / max(t.requests, 1) }

// share compares the first host with its neighbours at the same time, so that a backend that fails
// for everyone does not count against the new settings.
type share struct{ first, others tally }

func (s *share) worse() bool {
	return s.first.requests >= enoughRequests && s.others.requests >= enoughRequests && s.first.rate()-s.others.rate() >= muchWorse
}
