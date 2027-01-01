package watch

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/resolver"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/syslog"
)

const (
	settle = 30 * time.Second // after a start, until the proxy and other hosts have had time to report
	every  = 30 * time.Second
	// look is how long a round watches traffic. Other hosts learn within five seconds that somebody watches.
	look = 9 * time.Second
)

// Service watches. All fields are needed.
type Service struct {
	Store    *store.Store
	Control  *control.Controller
	Hosts    *hosts.Service
	Live     *live.Hub
	Machine  *machine.Meter
	CrowdSec *crowdsec.Service
	Syslog   *syslog.Service
	Local    bool // this host carries traffic
	Base     base.Client

	tracker *tracker
	noAAAA  bool // see resolver.NoAAAA

	mu     sync.Mutex
	saving error
}

// Start reads the problems that are known. Call it before anything else.
func (s *Service) Start(ctx context.Context) (err error) {
	s.noAAAA = resolver.NoAAAA()
	s.tracker, err = newTracker(ctx, s.Store)
	return err
}

// Saving returns why settings cannot be stored, or nil.
func (s *Service) Saving() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saving
}

// Run watches until ctx ends.
func (s *Service) Run(ctx context.Context) {
	for wait := settle; ; wait = every {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		v, err := s.look(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil { // nothing is known, so nothing started or ended; that it failed is news of its own
			slog.Error("could not look for problems", "err", err)
			continue
		}
		found, blind := v.conditions()
		s.tracker.update(ctx, found, blind)
	}
}

func (s *Service) look(ctx context.Context) (view, error) {
	saving := s.Store.CanSave(ctx)
	s.mu.Lock()
	s.saving = saving
	s.mu.Unlock()
	snapshot, problem := s.Control.Active()
	v := view{now: time.Now(), config: snapshot.Config, problem: problem, local: s.Local, health: s.Machine.Health(), saving: saving, noAAAA: s.noAAAA, base: s.Base.Status(ctx)}
	if c := s.CrowdSec.Status(); c.Alert {
		v.crowdsec = c.Problem
	} else if c.Empty {
		v.noAddresses = true
	}
	if _, export := s.Syslog.Current(); export.Alert {
		v.syslog = export.Problem
	}
	v.sample, v.scripts = s.watch(ctx)
	var err1, err2, err3 error
	v.hosts, err1 = s.Hosts.List(ctx)
	v.certs, err2 = s.Store.Certificates(ctx)
	v.attacks, err3 = s.Store.AttackCounts(ctx, v.now.Add(-waveTime))
	return v, errors.Join(err1, err2, err3)
}

// watch returns the last sample of a short look, with the average traffic over it, and how many
// requests met a failing script in that time.
func (s *Service) watch(ctx context.Context) (last live.Sample, scripts int64) {
	samples, stop := s.Live.Subscribe()
	defer stop()
	end := time.After(look)
	sites, n := map[string]live.Site{}, 0.0
	for {
		select {
		case <-ctx.Done():
			return last, scripts
		case <-end:
			for id, sum := range sites {
				last.Sites[id] = live.Site{PerSecond: sum.PerSecond / n, Errors: sum.Errors / n, Failing: sum.Failing}
			}
			return last, scripts
		case sample, open := <-samples:
			if !open {
				return last, scripts
			}
			// The hub hands the same maps to everybody, so what changes here is a copy.
			if n > 0 {
				scripts += max(0, sample.ScriptErrors-last.ScriptErrors)
			}
			last, n = sample, n+1
			last.Sites = map[string]live.Site{}
			for id, now := range sample.Sites {
				sum := sites[id]
				sum.PerSecond += now.PerSecond
				sum.Errors += now.Errors
				sum.Failing = now.Failing // the newest look counts
				sites[id] = sum
			}
		}
	}
}
