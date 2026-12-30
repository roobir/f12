package history

// What becomes of a minute that is over, and the totals since the start.

import (
	"context"
	"log/slog"
	"maps"

	"github.com/roobir/f12/internal/store"
)

// turn finishes the minute before if now is in another one. The caller holds r.mu.
func (r *Recorder) turn(now int64) {
	if at := now - now%minute; at != r.at {
		r.close()
		r.at = at
	}
}

func (r *Recorder) finish(at int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turn(at)
}

func (r *Recorder) close() {
	whole := 0.0
	if all := r.subjects[All]; all != nil {
		whole = all.weight
	}
	for subject, s := range r.subjects {
		over := s.weight
		if isSite(subject) {
			over = whole
		}
		r.done = append(r.done, store.FigureRow{Step: minute, Subject: subject, At: r.at, Figures: s.over(over).String()})
	}
	r.subjects = map[string]*sum{}
}

func (r *Recorder) save(ctx context.Context) {
	r.mu.Lock()
	rows := r.done
	r.done = nil
	r.mu.Unlock()
	if len(rows) == 0 {
		return
	}
	if err := r.store.SaveFigures(ctx, rows); err != nil {
		slog.Warn("the figures of a minute are lost", "err", err) // they are not worth keeping in memory while the disk is full
	}
}

// count adds to the totals. The caller holds r.mu.
func (r *Recorder) count(subject string, f Figures, seconds float64) {
	t := r.totals[subject]
	if t == nil {
		t = Figures{}
		r.totals[subject] = t
	}
	for _, name := range []string{Requests, Errors, Refused, Listed, Blocked} {
		t[name] += f[name] * seconds
	}
}

// Totals returns the requests of each site since F12 started, for programs that work out rates themselves.
func (r *Recorder) Totals() map[string]Figures {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]Figures, len(r.totals))
	for subject, f := range r.totals {
		out[subject] = maps.Clone(f)
	}
	return out
}
