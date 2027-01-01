package crowdsec

// Following one server for as long as F12 runs.

import (
	"context"
	"net/netip"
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
	sorted  blocklist.Sorted
	fullAt  time.Time // zero asks for everything next time
	off     bool      // and everyone knows
	full    bool      // there were more blocks than maxEntries
	wide    int       // ranges that are left out, see leftOut

	mu      sync.Mutex
	status  Status
	reasons map[netip.Prefix]known // see why.go
	failed  time.Time              // since when
	empty   time.Time              // since when it answers without any address; zero while it has some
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
	} else if got.Lost {
		s.fullAt = time.Time{}
	}
	if s.take(got, all, now) {
		leftOut := s.leftOut()
		s.remember(leftOut)
		all := s.list(leftOut)
		s.sorted = all.Sorted()
		s.publish(all)
	}
	s.note(nil)
}
