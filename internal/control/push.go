package control

// Sending configurations to the proxy.

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/resolver"
	"github.com/roobir/f12/internal/schemas"
	"github.com/roobir/f12/internal/xds"
)

// push compiles and sends cfg, first to the proxy beside this process and then to the other hosts.
// wait 0 sends without waiting for the local verdict; the verdict of other hosts comes from confirm.
func (c *Controller) push(ctx context.Context, cfg *model.Config, wait time.Duration) error {
	return c.pushAfter(ctx, cfg, wait, func(map[string][]byte) error { return nil })
}

// pushAfter asks trial before the settings go to all of the other hosts.
func (c *Controller) pushAfter(ctx context.Context, cfg *model.Config, wait time.Duration, trial func(map[string][]byte) error) error {
	certs, err := c.certificates(ctx)
	if err != nil {
		return err
	}
	offers, err := c.offers(ctx, cfg, certs)
	if err != nil {
		return err
	}
	var local error
	if c.opt.Local {
		if local = c.pushLocal(ctx, cfg, certs, wait); local != nil && !errors.Is(local, xds.ErrUnconfirmed) {
			return local
		}
	}
	if err := trial(offers); err != nil {
		return err
	}
	c.fleet.Offer(offers) // a stuck local proxy must not keep renewed certificates from other hosts
	return local
}

// offers compiles what each group of other hosts should run. They look up backends themselves.
func (c *Controller) offers(ctx context.Context, cfg *model.Config, certs []compile.Certificate) (map[string][]byte, error) {
	groups, err := c.fleet.Groups(ctx)
	if err != nil {
		return nil, err
	}
	offers := map[string][]byte{}
	for _, g := range groups {
		part := cfg.For(g)
		mine, err := c.needed(ctx, cfg, g, certs)
		if err != nil {
			return nil, err
		}
		out, err := c.compile(ctx, part, mine, nil)
		if err != nil {
			return nil, err
		}
		if offers[g], err = out.Marshal(part.Backends()); err != nil {
			return nil, err
		}
	}
	return offers, nil
}

func (c *Controller) compile(ctx context.Context, cfg *model.Config, certs []compile.Certificate, addresses map[string][]netip.Addr) (*compile.Output, error) {
	secrets, err := c.signInSecrets(ctx, cfg)
	if err != nil {
		return nil, err
	}
	cookies, err := c.cookieKey(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return compile.Compile(compile.Input{Config: cfg, SignIn: secrets, CookieKey: cookies, Certs: certs, Addresses: addresses,
		Bind: c.opt.Bind, HTTPPort: c.opt.HTTPPort, HTTPSPort: c.opt.HTTPSPort, HealthPort: c.opt.HealthPort, Blocklist: c.opt.Blocklist, Roots: c.opt.Roots, HealthLog: c.opt.HealthLog, WAF: c.filter(), Requests: c.reports()})
}

func (c *Controller) pushLocal(ctx context.Context, cfg *model.Config, certs []compile.Certificate, wait time.Duration) error {
	certs, err := c.needed(ctx, cfg, model.DefaultGroup, certs)
	if err != nil {
		return err
	}
	cfg = cfg.For(model.DefaultGroup)
	addresses, _ := c.resolver.Resolve(ctx, resolver.Names(cfg.Backends()))
	out, err := c.compile(ctx, cfg, certs, addresses)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, max(wait, time.Millisecond))
	defer cancel()
	if err := schemas.Install(c.filter().Schemas, out.Schemas); err != nil {
		return err
	}
	err = c.xds.Push(ctx, engine.LocalNode, out)
	c.setMessage("")
	if wait == 0 && errors.Is(err, xds.ErrUnconfirmed) {
		return nil
	} else if err != nil {
		c.setMessage(err.Error())
	}
	return err
}

// Refresh re-sends the active snapshot, picking up new certificates and addresses.
func (c *Controller) Refresh(ctx context.Context) error {
	c.changing.Lock()
	defer c.changing.Unlock()
	active, _ := c.Active()
	wait := confirmWithin
	if c.opt.Local && !c.xds.WaitConnected(ctx, engine.LocalNode, 0) {
		wait = 0 // the proxy gets everything when it is back
	}
	return c.push(ctx, active.Config, wait)
}

// WatchNames re-resolves member hostnames so a recreated container is found within seconds.
func (c *Controller) WatchNames(ctx context.Context, every time.Duration) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
		snap, _ := c.Active()
		if _, changed := c.resolver.Resolve(ctx, resolver.Names(snap.Config.For(model.DefaultGroup).Backends())); changed {
			if err := c.Refresh(ctx); err != nil {
				slog.Error("could not publish new member addresses", "err", err)
			}
		}
	}
}
