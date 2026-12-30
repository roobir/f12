package history

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/store"
)

const (
	minute  = int64(60) // seconds, as quarter
	quarter = 15 * minute

	keepMinutes  = 7 * 24 * time.Hour
	keepQuarters = 90 * 24 * time.Hour
	// mostRows is for each of both. It is some 100 MB, and enough for 48 busy sites; with more, the past is shorter.
	mostRows = 500_000

	lookEvery  = 10 * time.Second // at the machines
	longestGap = 15.0             // seconds that one sample may stand for
	usualGap   = 5.0
)

// Recorder turns samples into rows.
type Recorder struct {
	store *store.Store
	// machines returns how the hosts are doing, by name.
	machines func() map[string]machine.Health

	mu       sync.Mutex
	at       int64 // the minute that is being measured, in Unix seconds
	before   int64 // the last sample, in milliseconds
	subjects map[string]*sum
	done     []store.FigureRow
	totals   map[string]Figures // see Totals

	rolled int64 // quarters before this moment are complete; only Run uses it
}

// New makes a recorder. Hand it every sample with Add.
func New(st *store.Store, machines func() map[string]machine.Health) *Recorder {
	return &Recorder{store: st, machines: machines, subjects: map[string]*sum{}, totals: map[string]Figures{}}
}

// Run stores what was measured until ctx ends, and then the rest.
func (r *Recorder) Run(ctx context.Context) {
	tick := time.NewTicker(lookEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer cancel()
			r.finish(0)
			r.save(last)
			return
		case <-tick.C:
		}
		now := time.Now()
		r.look(now)
		r.save(ctx)
		if err := r.rollUp(ctx, now.Unix()); err != nil && ctx.Err() == nil {
			slog.Warn("summing up the figures over time failed; trying again", "err", err)
		}
	}
}

// Add takes a sample of all hosts together.
func (r *Recorder) Add(s live.Sample) {
	r.mu.Lock()
	defer r.mu.Unlock()
	passed := float64(s.At-r.before) / 1000
	if r.before = s.At; passed <= 0 || passed > longestGap {
		passed = usualGap
	}
	r.turn(s.At / 1000)
	all := &sum{}
	for id, site := range s.Sites {
		f := ofSite(site)
		all.add(f, 1)
		r.count(SiteSubject(id), f, passed)
		if f[Requests]+f[Refused]+f[Listed] > 0 {
			r.of(SiteSubject(id)).add(f, passed)
		}
	}
	r.of(All).add(all.over(1), passed)
}

// Block notes attacks that were blocked.
func (r *Recorder) Block(site string, requests int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turn(time.Now().Unix())
	f := Figures{Blocked: float64(requests)}
	r.of(All).add(f, 0)
	r.of(SiteSubject(site)).add(f, 0)
	r.count(SiteSubject(site), f, 1)
}

func (r *Recorder) look(now time.Time) {
	machines := r.machines()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turn(now.Unix())
	for name, h := range machines {
		r.of(HostSubject(name)).add(ofMachine(h), 1)
	}
}

func (r *Recorder) of(subject string) *sum {
	s := r.subjects[subject]
	if s == nil {
		s = &sum{}
		r.subjects[subject] = s
	}
	return s
}
