package app

// The way of the block list: from CrowdSec to this host and to all others.

import (
	"context"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/listed"
	"github.com/roobir/f12/internal/roots"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/syslog"
)

// reputation prepares the list. It must be on the disk before Envoy gets settings that name it.
func (c Config) reputation(ctx context.Context, g *errgroup.Group, ctl *control.Controller, fleet *hosts.Service) (*crowdsec.Service, error) {
	publish := fleet.OfferBlocklist
	if c.Mode != ModeControl {
		blocked, err := keepFiles(ctx, g, c.RunDir)
		if err != nil {
			return nil, err
		}
		publish = func(l blocklist.List) { blocked.Set(l); fleet.OfferBlocklist(l) }
	}
	s := crowdsec.New(ctl.CrowdSec, publish)
	ctl.Changed = s.Wake
	return s, nil
}

// visitors keeps whom the list kept out, from the requests that this host and the others report.
func visitors(st *store.Store, why *crowdsec.Service, siem *syslog.Service, fleet *hosts.Service) *listed.Tracker {
	t := listed.New(st, why.Lookup)
	siem.Local().Also = func(r []access.Request) { t.Add("", r) }
	fleet.Requests = func(host string, in link.Requests) { t.Add(host, in.Requests); siem.Remote(host, in) }
	return t
}

// keepFiles looks after the files that the Envoy on this host reads.
func keepFiles(ctx context.Context, g *errgroup.Group, runDir string) (*blocklist.Keeper, error) {
	if err := roots.Place(runDir); err != nil {
		return nil, err
	}
	k, err := blocklist.Open(runDir)
	if err != nil {
		return nil, err
	}
	g.Go(func() error { k.Run(ctx); return nil })
	return k, nil
}
