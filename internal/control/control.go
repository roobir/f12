// Package control connects the parts: it takes configuration from the store, compiles it,
// pushes it to the proxy and only records it as a snapshot once the proxy has accepted it.
package control

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/resolver"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf"
	"github.com/roobir/f12/internal/xds"
)

// Options are the data-plane facts that are not part of the configuration.
type Options struct {
	// Local says that an Envoy runs beside this process, as in the all-in-one container.
	Local      bool
	Bind       string
	HTTPPort   int
	HTTPSPort  int
	HealthPort int              // 0 turns it off
	Blocklist  string           // see package blocklist
	Roots      string           // see package roots
	HealthLog  string           // see engine.HealthLog
	WAF        waf.Installation // at the start; UseRules changes it
	Requests   bool             // hosts report each request; at the start, UseRequests changes it
}

// Fleet is the other hosts; see package hosts.
type Fleet interface {
	Groups(ctx context.Context) ([]string, error)
	// Try gives settings to one host of each group and judges how that goes.
	Try(ctx context.Context, t hosts.Trial) error
	Offer(byGroup map[string][]byte)
	Confirm(ctx context.Context) error
	// Older lists the hosts that run something before a version.
	Older(ctx context.Context, version string) ([]string, error)
}

// Controller serialises every change to the running configuration.
type Controller struct {
	store    *store.Store
	xds      *xds.Server
	fleet    Fleet
	resolver *resolver.Resolver
	opt      Options

	// Changed is called after other settings became active. It must not wait for anything.
	Changed func()

	changing sync.Mutex // held for the length of a change, which can take seconds

	mu       sync.Mutex // guards the fields below, for a moment only
	requests bool
	rules    waf.Installation
	active   *store.Snapshot
	message  string // last problem while applying, for the status page
}

// New creates a controller; call Restore before serving.
func New(s *store.Store, x *xds.Server, fleet Fleet, opt Options) *Controller {
	return &Controller{store: s, xds: x, fleet: fleet, resolver: resolver.New(), opt: opt, rules: opt.WAF, requests: opt.Requests, Changed: func() {}}
}

const (
	confirmWithin = 10 * time.Second
	connectWithin = 2 * time.Second // bridges the moment after a restart of either side
)

// Restore loads the newest snapshot at start-up. On first boot it commits an empty one, so the
// ports answer with a clear message instead of refusing connections.
func (c *Controller) Restore(ctx context.Context) error {
	snap, err := c.store.Snapshot(ctx, 0)
	if errors.Is(err, store.ErrNotFound) {
		cfg, derr := c.store.Draft(ctx)
		if derr != nil {
			return derr
		}
		snap, err = c.store.Commit(ctx, cfg, "f12", "First start")
	}
	if err != nil {
		return err
	}
	c.changing.Lock()
	defer c.changing.Unlock()
	c.setActive(snap)
	if err := c.push(ctx, snap.Config, 0); err != nil && !errors.Is(err, xds.ErrUnconfirmed) {
		return err
	}
	return nil
}

// Commit publishes the draft.
func (c *Controller) Commit(ctx context.Context, author, comment string) (*store.Snapshot, error) {
	c.changing.Lock()
	defer c.changing.Unlock()
	cfg, err := c.store.Draft(ctx)
	if err != nil {
		return nil, err
	}
	return c.publish(ctx, cfg, watchFor(cfg), author, comment)
}

// Rollback publishes an old snapshot again, as a new one, and resets the draft to match.
func (c *Controller) Rollback(ctx context.Context, seq int64, author string) (*store.Snapshot, error) {
	c.changing.Lock()
	defer c.changing.Unlock()
	old, err := c.store.Snapshot(ctx, seq)
	if err != nil {
		return nil, err
	}
	// These settings have proven themselves, and going back is often urgent: no time to watch.
	snap, err := c.publish(ctx, old.Config, 0, author, fmt.Sprintf("Rolled back to version %d", seq))
	if err != nil {
		return nil, err
	}
	return snap, c.store.ReplaceDraft(ctx, old.Config)
}

func (c *Controller) publish(ctx context.Context, cfg *model.Config, watch time.Duration, author, comment string) (*store.Snapshot, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := waf.Check(cfg, c.filter()); err != nil {
		return nil, err
	}
	for _, check := range []func(context.Context, *model.Config) error{c.checkSignIn, c.checkCrowdSec, c.checkSchemas} {
		if err := check(ctx, cfg); err != nil {
			return nil, err
		}
	}
	var snap *store.Snapshot
	err := c.tryWith(ctx, cfg, watch, func(ctx context.Context) (err error) {
		snap, err = c.store.Commit(ctx, cfg, author, comment)
		return err
	}, func() {})
	if err != nil {
		return nil, err
	}
	c.setActive(snap)
	c.Changed()
	return snap, nil
}
