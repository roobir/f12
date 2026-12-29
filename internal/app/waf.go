package app

// The attack filter's part of the start-up.

import (
	"context"
	"path/filepath"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/learn"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/schemas"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf"
	"github.com/roobir/f12/internal/waf/attack"
)

// firewall opens the store of firewall rules and puts the ones in use on the disk.
func (c Config) firewall(ctx context.Context, st *store.Store, releases *feed.Feed) (*rules.Service, waf.Installation, error) {
	keys, err := release.TrustedKeys()
	if err != nil {
		return nil, waf.Installation{}, err
	}
	running, err := release.ParseVersion(release.Current)
	if err != nil {
		return nil, waf.Installation{}, err
	}
	if err := c.forgetSchemas(ctx, st); err != nil {
		return nil, waf.Installation{}, err
	}
	st.Learned = learn.Open(filepath.Join(c.DataDir, learn.File))
	s, err := rules.New(ctx, rules.Options{Store: st, Feed: releases, Keys: keys, Running: running,
		Image: c.Rules, Dir: rulepack.Dir(c.DataDir), Socket: filepath.Join(c.RunDir, attack.Socket)})
	if err != nil {
		return nil, waf.Installation{}, err
	}
	installed, err := s.Installation(ctx)
	return s, installed, err
}

// forgetSchemas removes the schemas of earlier settings. While F12 runs, it only adds some.
func (c Config) forgetSchemas(ctx context.Context, st *store.Store) error {
	newest, err := st.Snapshots(ctx, 1)
	if err != nil || len(newest) == 0 {
		return err
	}
	active, err := st.Snapshot(ctx, newest[0].Seq)
	if err != nil {
		return err
	}
	keep := []map[string][]byte{}
	for i := range active.Config.Endpoints {
		keep = append(keep, waf.Schemas(&active.Config.Endpoints[i]))
	}
	return schemas.Prune(schemas.Dir(rulepack.Dir(c.DataDir)), keep...)
}

// listenAttacks collects what the filter in the Envoy on this host finds.
func (c Config) listenAttacks(ctx context.Context, g *errgroup.Group) *attack.Buffer {
	found := &attack.Buffer{}
	g.Go(func() error { return attack.Listen(ctx, filepath.Join(c.RunDir, attack.Socket), found.Take) })
	return found
}
