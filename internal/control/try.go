package control

// Changing what runs, with a way back.

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

// UseRules switches every host to other firewall rules, and keeps the old ones if the settings do
// not load with them or a proxy refuses them. save records the change.
func (c *Controller) UseRules(ctx context.Context, rules waf.Installation, save func(context.Context) error) error {
	c.changing.Lock()
	defer c.changing.Unlock()
	active, _ := c.Active()
	if err := waf.Check(active.Config, rules); err != nil {
		return err
	}
	before := c.filter()
	c.setFilter(rules)
	return c.tryWith(ctx, active.Config, watchFor(active.Config), save, func() { c.setFilter(before) })
}

// UseRequests makes every host report the requests of visitors, or stop that. save records the change.
func (c *Controller) UseRequests(ctx context.Context, on bool, save func(context.Context) error) error {
	c.changing.Lock()
	defer c.changing.Unlock()
	before := c.reports()
	if before == on {
		return save(ctx)
	}
	active, _ := c.Active()
	c.setReports(on)
	return c.tryWith(ctx, active.Config, watchFor(active.Config), save, func() { c.setReports(before) })
}

// watchFor is how long the first host of a group carries traffic with new settings before the
// others get them.
func watchFor(cfg *model.Config) time.Duration {
	return time.Duration(cfg.Settings.TryForSecs) * time.Second
}

// tryWith sends cfg to one host of each group, then to every proxy, and then calls save. When anything fails it calls undo, and all
// proxies get the active settings back.
func (c *Controller) tryWith(ctx context.Context, cfg *model.Config, watch time.Duration, save func(context.Context) error, undo func()) error {
	// A browser that goes away must not leave a half-finished change behind.
	ctx = context.WithoutCancel(ctx)
	wait := confirmWithin
	if c.opt.Local && !c.xds.WaitConnected(ctx, engine.LocalNode, connectWithin) {
		slog.Warn("the proxy is not running; it will receive this configuration when it starts")
		wait = 0
	}
	err := c.pushAfter(ctx, cfg, wait, func(offers map[string][]byte) error {
		return c.fleet.Try(ctx, hosts.Trial{ByGroup: offers, Accept: confirmWithin, Watch: watch, Site: siteNames(cfg)})
	})
	if err == nil {
		err = c.confirm(ctx)
	}
	if err == nil {
		err = save(ctx)
	}
	if err != nil {
		undo()
		active, _ := c.Active()
		return errors.Join(err, c.push(ctx, active.Config, 0))
	}
	return nil
}

func siteNames(cfg *model.Config) func(id string) string {
	return func(id string) string {
		for _, s := range cfg.Sites {
			if s.ID == id {
				return s.Name
			}
		}
		return id
	}
}

// confirm waits for the other hosts, which got the configuration after the local proxy took it.
func (c *Controller) confirm(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, confirmWithin)
	defer cancel()
	return c.fleet.Confirm(ctx)
}
