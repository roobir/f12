package agent

// How good the connection to the control host is, measured with the reports themselves.

import (
	"slices"
	"time"

	"github.com/roobir/f12/internal/link"
)

// pulse remembers how the latest reports went.
type pulse struct {
	answered bool // the connection is open, so the next report does not measure how it is opened
	took     time.Duration
	missed   []time.Time
}

// note records a report that was sent at start and answered, or not, at end.
func (p *pulse) note(start, end time.Time, err error) {
	if err != nil {
		p.answered, p.took = false, 0
		p.missed = append(p.missed, end)
		return
	}
	if p.answered {
		p.took = end.Sub(start)
	}
	p.answered = true
}

// into adds the figures to the next report.
func (p *pulse) into(r *link.Report, now time.Time) {
	p.missed = slices.DeleteFunc(p.missed, func(at time.Time) bool { return now.Sub(at) > link.MissedWithin })
	r.Millis, r.Missed = float64(p.took.Microseconds())/1000, len(p.missed)
}
