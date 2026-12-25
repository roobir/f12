// Package app assembles the f12 server: storage, the xDS service for Envoy, certificate renewal,
// live figures and the administration page.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/admintls"
	"github.com/roobir/f12/internal/api"
	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/roots"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/watch"
	"github.com/roobir/f12/internal/xds"
)

const (
	resolveEvery = 10 * time.Second // how soon a recreated container is found
)

// Serve runs F12 until ctx ends or a part of it fails.
func Serve(ctx context.Context, c Config) error {
	if err := c.checkDatabase(); err != nil {
		return err
	}
	unlock, err := lock(filepath.Join(c.DataDir, "f12.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	g, ctx := errgroup.WithContext(ctx)
	status, err := serveReady(ctx, g, c.RunDir, launcher.StatusMigrating)
	if err != nil {
		return err
	}
	box, err := c.Key.Box()
	if err != nil {
		return err
	}
	g.Go(func() error {
		if c.Database.URL != "" {
			return c.takeTurns(ctx, box, status)
		}
		if err := store.CheckMoved(c.DataDir); err != nil {
			return err
		}
		st, err := store.Open(ctx, c.DataDir, box)
		if err != nil {
			return err
		}
		defer func() {
			if err := st.Close(); err != nil {
				slog.Error("close the database", "err", err)
			}
		}()
		return c.active(ctx, st, status)
	})
	return g.Wait()
}

// active is everything that only one control host does at a time. Nothing of it is left when it
// returns, because it may have to start again.
func (c Config) active(ctx context.Context, st *store.Store, status *atomic.Value) error {
	status.Store(launcher.StatusStarting)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	g, ctx := errgroup.WithContext(ctx)
	if err := c.start(ctx, g, st); err != nil {
		cancel()
		return errors.Join(err, g.Wait())
	}
	status.Store(launcher.StatusReady)
	slog.Info("F12 is ready", "version", release.Current, "admin port", c.AdminPort)
	return g.Wait()
}

func (c Config) start(ctx context.Context, g *errgroup.Group, st *store.Store) error {
	fleet, err := hosts.New(ctx, st)
	if err != nil {
		return err
	}
	releases := feed.New(c.UpdateSource)
	firewall, filter, err := c.firewall(ctx, st, releases)
	if err != nil {
		return err
	}
	x, local := xds.New(), c.Mode != ModeControl
	ctl := control.New(st, x, fleet, control.Options{Local: local, Bind: c.Bind, HTTPPort: c.HTTPPort, HTTPSPort: c.HTTPSPort, HealthPort: c.HealthPort,
		Blocklist: blocklist.File(c.RunDir), Roots: roots.File(c.RunDir), WAF: filter})
	firewall.Control = ctl
	reputation, err := c.reputation(ctx, g, ctl, fleet)
	if err != nil {
		return err
	}
	if err := ctl.Restore(ctx); err != nil {
		return fmt.Errorf("load the configuration: %w", err)
	}
	if local {
		if err := serveXDS(ctx, g, x, filepath.Join(c.RunDir, engine.XDSSocket)); err != nil {
			return err
		}
		g.Go(func() error { ctl.WatchNames(ctx, resolveEvery); return nil })
		g.Go(func() error { return c.followStandby(ctx, fleet) })
		found := c.listenAttacks(ctx, g)
		g.Go(func() error { found.Run(ctx, st.AddLocalAttacks); return nil })
	}
	manager, hub := acme.NewManager(st, ctl.Refresh), live.New(c.samples(fleet))
	if err := c.serveHosts(ctx, g, fleet, ctl, hub); err != nil {
		return err
	}
	meter := machine.New(c.DataDir)
	watcher := &watch.Service{Store: st, Control: ctl, Hosts: fleet, Live: hub, Machine: meter, CrowdSec: reputation, Local: local}
	if err := watcher.Start(ctx); err != nil {
		return err
	}
	handler, err := c.handler(ctx, &api.Server{Watch: watcher, Store: st, Control: ctl, ACME: manager, Live: hub, Hosts: fleet, Rules: firewall, CrowdSec: reputation,
		Machine: c.machine(), Envoy: c.Envoy, RunDir: c.RunDir}, releases)
	if err != nil {
		return err
	}
	admin, err := c.listen(ctx, c.AdminPort)
	if err != nil {
		return err
	}
	g.Go(func() error { manager.Run(ctx); return nil })
	g.Go(func() error { firewall.Run(ctx); return nil })
	g.Go(func() error { reputation.Run(ctx); return nil })
	g.Go(func() error { hub.Run(ctx); return nil })
	g.Go(func() error { meter.Run(ctx); return nil })
	g.Go(func() error { watcher.Run(ctx); return nil })
	serveHTTP(ctx, g, admintls.New(admin, ctl.AdminCertificate), handler)
	return nil
}
