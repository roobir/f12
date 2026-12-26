package syslog

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
)

// alertAfter leaves out a server that only restarts.
const alertAfter = 30 * time.Second

// Status is how the export is doing.
type Status struct {
	Sent    int64  `json:"sent"` // since F12 started
	Dropped int64  `json:"dropped"`
	Problem string `json:"problem,omitempty"`
	Since   int64  `json:"since,omitempty"` // of the problem
	LastAt  int64  `json:"lastAt,omitempty"`
	Alert   bool   `json:"-"` // it goes on
}

// Service sends what is new. Only the control host has one, so nothing is sent twice.
type Service struct {
	// Config returns what is live, for the names of sites. Set it before Run.
	Config func() *model.Config

	store *store.Store
	host  string
	wake  chan struct{}
	local access.Buffer

	mu       sync.Mutex
	settings Settings
	status   Status
	remote   map[string]*access.Buffer // by host

	follow follower // these belong to Run
	out    *sender
	failed time.Time // the last time
}

// New loads the settings.
func New(ctx context.Context, st *store.Store) (*Service, error) {
	settings, err := Load(ctx, st)
	if err != nil {
		return nil, err
	}
	name, err := os.Hostname()
	if err != nil {
		name = app
	}
	return &Service{store: st, host: name, wake: make(chan struct{}, 1), settings: settings, remote: map[string]*access.Buffer{}, follow: follower{store: st}}, nil
}

// Local receives what visitors asked the proxy beside this process for.
func (s *Service) Local() *access.Buffer { return &s.local }

// Remote receives the same from another host.
func (s *Service) Remote(host string, in link.Requests) {
	s.mu.Lock()
	b := s.remote[host]
	if b == nil {
		b = &access.Buffer{}
		s.remote[host] = b
	}
	s.mu.Unlock()
	b.Add(in.Dropped, in.Requests...)
}

// WantsRequests reports whether the proxies have to report each request now.
func (s *Service) WantsRequests() bool {
	settings, _ := s.Current()
	return settings.WantsRequests()
}

// Current returns the settings and how it goes.
func (s *Service) Current() (Settings, Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.status
	out.Alert = out.Since > 0 && time.Since(time.Unix(out.Since, 0)) > alertAfter
	return s.settings, out
}

// Save checks and stores settings. apply runs the function that it gets, after telling the proxies whether to
// report requests.
func (s *Service) Save(ctx context.Context, next Settings, apply func(ctx context.Context, requests bool, save func(context.Context) error) error) error {
	if err := next.check(); err != nil {
		return err
	}
	if next.Enabled && next.Host == "" {
		return ErrSettings("enter the server")
	}
	if err := apply(ctx, next.WantsRequests(), func(ctx context.Context) error { return save(ctx, s.store, settingsKey, next) }); err != nil {
		return err
	}
	s.mu.Lock()
	s.settings = next
	s.status.Problem, s.status.Since = "", 0
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}

// Test sends one message with settings that need not be stored.
func (s *Service) Test(ctx context.Context, with Settings) error {
	if err := with.check(); err != nil {
		return err
	}
	if with.Host == "" {
		return ErrSettings("enter the server")
	}
	m := message{at: time.Now(), severity: info, kind: kindTest, id: "TEST", text: "F12 can reach this server.", fields: []field{{"version", release.Current}}}
	return try(ctx, with, m.format(with.Format, s.host))
}
