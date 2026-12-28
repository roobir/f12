// Package watch notices problems with the sites, the hosts and F12 itself, and keeps a log of them. It
// logs that a problem starts and that it ends, not every time that it is still there.
package watch

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/roobir/f12/internal/store"
)

// Severities.
const (
	Critical = "critical" // visitors notice, or soon will
	Warning  = "warning"
)

// goneAfter is how many rounds a problem must be absent to be over, so that a server that comes and
// goes is one event and not a hundred.
const goneAfter = 2

// Condition is something that is wrong now.
type Condition struct {
	Code, Severity     string
	Kind, Object, Name string
	Message            string
	Rounds             int // how many rounds in a row before it counts; 0 is the same as 1
}

type key struct{ code, object string }

func (c Condition) key() key { return key{c.Code, c.Object} }

// log is where problems are kept.
type log interface {
	StartIncident(ctx context.Context, i store.Incident) (int64, error)
	EndIncident(ctx context.Context, id, at int64) error
	OpenIncidents(ctx context.Context) ([]store.Incident, error)
}

type tracker struct {
	log log
	now func() time.Time

	seen map[key]int // rounds in a row, for what does not count yet

	mu   sync.Mutex
	open map[key]*problem
}

type problem struct {
	store.Incident
	absent int
}

// newTracker goes on with the problems that were open when F12 stopped.
func newTracker(ctx context.Context, l log) (*tracker, error) {
	t := &tracker{log: l, now: time.Now, seen: map[key]int{}, open: map[key]*problem{}}
	known, err := l.OpenIncidents(ctx)
	for _, i := range known {
		t.open[key{i.Code, i.Object}] = &problem{Incident: i}
	}
	return t, err
}

// update takes what is wrong in this round. blind lists codes about which this round knows nothing.
func (t *tracker) update(ctx context.Context, found []Condition, blind []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rounds := map[key]int{}
	for _, c := range found {
		k := c.key()
		if p := t.open[k]; p != nil {
			p.absent, p.Message, p.Name, p.Severity = 0, c.Message, c.Name, c.Severity
			continue
		}
		rounds[k] = t.seen[k] + 1
		if rounds[k] >= c.Rounds {
			t.start(ctx, c)
			delete(rounds, k)
		}
	}
	t.seen = rounds
	for k, p := range t.open {
		if slices.ContainsFunc(found, func(c Condition) bool { return c.key() == k }) || slices.Contains(blind, k.code) {
			continue
		}
		if p.absent++; p.absent >= goneAfter {
			t.end(ctx, k, p)
		}
	}
}

func (t *tracker) start(ctx context.Context, c Condition) {
	i := store.Incident{Code: c.Code, Severity: c.Severity, Kind: c.Kind, Object: c.Object, Name: c.Name, Message: c.Message, Started: t.now().Unix()}
	level := slog.LevelWarn
	if c.Severity == Critical {
		level = slog.LevelError
	}
	// The container log gets it too, also when the database is what failed.
	slog.Log(ctx, level, "problem started", "event", c.Code, "severity", c.Severity, "object", c.Name, "message", c.Message)
	id, err := t.log.StartIncident(ctx, i)
	if err != nil {
		slog.Error("could not write the event log", "err", err)
	}
	i.ID = id
	t.open[c.key()] = &problem{Incident: i}
}

func (t *tracker) end(ctx context.Context, k key, p *problem) {
	now := t.now().Unix()
	if err := t.log.EndIncident(ctx, p.ID, now); err != nil {
		slog.Error("could not write the event log", "err", err)
		return // the next round tries again
	}
	slog.Info("problem ended", "event", p.Code, "severity", p.Severity, "object", p.Name, "seconds", now-p.Started)
	delete(t.open, k)
}

// current lists what goes on: the critical ones first, then the newest.
func (t *tracker) current() []store.Incident {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := []store.Incident{}
	for _, p := range t.open {
		i := p.Incident
		i.Fading = p.absent > 0
		out = append(out, i)
	}
	slices.SortFunc(out, func(a, b store.Incident) int {
		if a.Severity != b.Severity {
			if a.Severity == Critical {
				return -1
			}
			return 1
		}
		if a.Started != b.Started {
			return int(b.Started - a.Started)
		}
		return int(b.ID - a.ID)
	})
	return out
}
