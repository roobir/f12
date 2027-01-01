// Package hosts is the control host's side of running several hosts: it lets new ones join, hands
// each the settings of its group and keeps track of how they are doing.
package hosts

import (
	"context"
	"crypto/tls"
	"sync"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/store"
)

// offlineAfter is how long a silent host still counts as connected.
const offlineAfter = 30 * time.Second

// Service holds what the control host knows about the others.
type Service struct {
	store *store.Store
	root  *pki.Root
	done  <-chan struct{} // F12 is stopping

	// Joined is called after a host joined; Watched reports whether someone looks at live figures.
	Joined  func(context.Context)
	Watched func() bool
	// Requests receives what visitors asked other hosts for; nil drops it.
	Requests func(host string, in link.Requests)
	// Sites returns a question: does a site exist? What hosts say about others is dropped. Nil believes everything.
	Sites func(context.Context) func(id string) bool
	// BinDir has the installed versions of F12, for the other hosts.
	BinDir string

	mu        sync.Mutex
	offers    map[string]offer    // by group
	trial     *trial              // while new settings are on the first hosts only
	blocks    offer               // the list of blocked addresses, for all
	state     map[string]*state   // by host ID
	standby   map[string]bool     // by host ID, or Local
	questions map[string]question // by group; see Check
	orders    map[string]string   // by host ID; for the helpers of their systems, see package base
	rollout   *rollout            // of a version of F12; nil while there is none
	offered   signal              // new offers, or a host was removed
	reported  signal              // a host said something

	certMu sync.Mutex
	cert   *tls.Certificate
}

// offer is the configuration that a group should run.
type offer struct {
	version string
	body    []byte
}

// state is what a host last said. It is not stored: every host reports within seconds.
type state struct {
	host    store.Host
	contact time.Time // zero once the host hung up
	since   time.Time // when it came, or came back
	stored  time.Time // when the database last heard about it
	address string
	report  *link.Report
	at      time.Time // of the report
	// sound says that the host accepted settings before. A host with a problem of its own, such as
	// an occupied port, refuses everything and must not stop changes for the others.
	sound bool
	busy  chan struct{} // has an entry for each request that the host is sending, see few
}

func (s *state) online() bool { return time.Since(s.contact) < offlineAfter }

// signal wakes everyone who waits for a change. Its owner's lock protects it.
type signal chan struct{}

func (s *signal) wake() {
	close(*s)
	*s = make(signal)
}

// New loads the internal authority, creating it on the first start. The service ends its open
// requests when ctx ends.
func New(ctx context.Context, st *store.Store) (*Service, error) {
	root, err := authority(ctx, st)
	if err != nil {
		return nil, err
	}
	standby, err := st.Standby(ctx)
	if err != nil {
		return nil, err
	}
	away := map[string]bool{}
	for _, id := range standby {
		away[id] = true
	}
	return &Service{store: st, standby: away, root: root, done: ctx.Done(), Joined: func(context.Context) {}, Watched: func() bool { return false },
		orders: map[string]string{}, offers: map[string]offer{}, state: map[string]*state{}, offered: make(signal), reported: make(signal)}, nil
}

func authority(ctx context.Context, st *store.Store) (*pki.Root, error) {
	text, err := st.EnsureSecret(ctx, "hosts/authority", func() ([]byte, error) {
		root, err := pki.NewRoot()
		if err != nil {
			return nil, err
		}
		return root.Encode()
	})
	if err != nil {
		return nil, err
	}
	return pki.ParseRoot(text)
}

// Remove shuts a host out. It keeps its last settings, but gets nothing new. Used beside a running
// F12, it takes effect with the host's next request, a few seconds later.
func Remove(ctx context.Context, st *store.Store, id string) (name string, err error) {
	h, err := st.Host(ctx, id)
	if err != nil {
		return "", err
	}
	if h.Automatic { // or it would be back within seconds
		if err := st.SetSecret(ctx, automaticOff, []byte("off")); err != nil {
			return "", err
		}
	}
	if err := st.DeleteHost(ctx, id); err != nil {
		return "", err
	}
	news(ctx, st, HostRemoved, h.ID, h.Name, h.Name+" was removed and gets no more settings.")
	return h.Name, nil
}

// Remove shuts a host out at once.
func (s *Service) Remove(ctx context.Context, id string) (name string, err error) {
	if name, err = Remove(ctx, s.store, id); err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.state, id)
	delete(s.standby, id)
	s.rollout.leave(id)
	s.offered.wake()
	return name, nil
}
