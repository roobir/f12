package live

// The last minutes, in memory.

import "time"

const (
	pastLength = 5 * time.Minute
	pastStep   = 5 * time.Second
)

// Moment is what a chart needs of a sample.
type Moment struct {
	At    int64           `json:"at"` // milliseconds
	Sites map[string]Site `json:"sites"`
}

type past []Moment

// add keeps one sample of every step, so that the memory it takes does not depend on who watches. If the clock went
// back, it starts over.
func (p *past) add(s Sample) {
	if n := len(*p); n > 0 {
		switch gone := s.At - (*p)[n-1].At; {
		case gone < 0:
			*p = nil
		case gone < pastStep.Milliseconds()*9/10: // a tick is never exact
			return
		}
	}
	*p = append(*p, Moment{s.At, s.Sites})
	for len(*p) > 0 && s.At-(*p)[0].At > pastLength.Milliseconds() {
		*p = (*p)[1:]
	}
}
