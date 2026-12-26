package crowdsec

// Following one server for as long as F12 runs.

import (
	"context"
	"sync"
	"time"

	"github.com/roobir/f12/internal/blocklist"
)

const (
	pullEvery = 10 * time.Second
	// allEvery repairs what may have been missed: a server with a problem of its own can leave
	// decisions out without saying so.
	allEvery = time.Hour
	// rounding is how much the end of the same block can differ between two answers, in seconds.
	rounding = 5
)

// Service follows the server in the running settings. While that is away, sites stay open and
// blocks end when they were meant to.
type Service struct {
	server  func(context.Context) (*Server, error) // nil when CrowdSec is off
	publish func(blocklist.List)
	wake    chan struct{}

	// Only Run uses these.
	current *Server
	entries map[int64]entry // by the ID of the decision
	fullAt  time.Time       // zero asks for everything next time
	off     bool            // and everyone knows

	mu     sync.Mutex
	status Status
	failed time.Time // since when
	empty  time.Time // since when it answers without any address; zero while it has some
}

// New creates a service. It publishes nothing until it knows better than those who already have a
// list from before a restart.
func New(server func(context.Context) (*Server, error), publish func(blocklist.List)) *Service {
	return &Service{server: server, publish: publish, wake: make(chan struct{}, 1), entries: map[int64]entry{}}
}

// Wake makes Run look at the settings at once.
func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Run follows the server until ctx ends.
func (s *Service) Run(ctx context.Context) {
	tick := time.NewTicker(pullEvery)
	defer tick.Stop()
	for {
		s.step(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.wake:
		}
	}
}

func (s *Service) step(ctx context.Context) {
	server, err := s.server(ctx)
	if err == nil && server == nil {
		s.turnOff()
		return
	}
	s.off = false
	if err != nil {
		s.note(err)
		return
	}
	was := s.current
	s.current = server
	if was == nil || *was != *server {
		s.fullAt = time.Time{}
	}
	all := time.Since(s.fullAt) > allEvery
	got, err := server.pull(ctx, all)
	if err != nil {
		s.fullAt = time.Time{} // the server may think that it told everything
		s.note(err)
		return
	}
	now := time.Now()
	if all {
		s.fullAt = now
	}
	if s.take(got, all, now) {
		s.publish(s.list())
	}
	s.note(nil)
}

// turnOff forgets everything, once.
func (s *Service) turnOff() {
	if s.off {
		return
	}
	s.off, s.current = true, nil
	clear(s.entries)
	s.publish(blocklist.List{})
	s.set(func(st *Status) { *st, s.empty = Status{}, time.Time{} })
}

// take applies the news and reports whether it changed anything.
func (s *Service) take(n *news, all bool, now time.Time) (changed bool) {
	gone := map[int64]bool{} // also blocks that came and went since the last answer
	if all {
		clear(s.entries)
		changed = true
	} else {
		for _, d := range n.Deleted {
			gone[d.ID] = true
			if e, ok := s.entries[d.ID]; ok {
				delete(s.entries, d.ID)
				changed = changed || e.until > now.Unix() // the others end without being told
			}
		}
	}
	for id, e := range s.entries {
		if e.until <= now.Unix() {
			delete(s.entries, id)
		}
	}
	for _, d := range n.New {
		if network, until, ok := d.block(now); ok && until > now.Unix() && !gone[d.ID] {
			if e, known := s.entries[d.ID]; !known || until > e.until+rounding {
				s.entries[d.ID], changed = entry{network, until}, true
			}
		}
	}
	return changed
}

func (s *Service) list() blocklist.List {
	out := blocklist.List{}
	for _, e := range s.entries {
		out.Add(e.network, e.until)
	}
	return out
}
