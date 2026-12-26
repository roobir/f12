package app

// What a control host does when it carries traffic itself.

import (
	"context"
	"path/filepath"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/syslog"
	"github.com/roobir/f12/internal/xds"
)

const resolveEvery = 10 * time.Second // how soon a recreated container is found

type part struct {
	xds    *xds.Server
	ctl    *control.Controller
	fleet  *hosts.Service
	store  *store.Store
	syslog *syslog.Service
}

// carry looks after the Envoy beside this process.
func (c Config) carry(ctx context.Context, g *errgroup.Group, p part) error {
	if err := serveXDS(ctx, g, p.xds, p.syslog.Local(), filepath.Join(c.RunDir, engine.XDSSocket)); err != nil {
		return err
	}
	g.Go(func() error { p.ctl.WatchNames(ctx, resolveEvery); return nil })
	g.Go(func() error { return c.followStandby(ctx, p.fleet) })
	found := c.listenAttacks(ctx, g)
	g.Go(func() error { found.Run(ctx, p.store.AddLocalAttacks); return nil })
	return nil
}
