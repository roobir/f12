package agent

// The two conversations of a connected host: fetching settings and reporting.

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/served"
	"github.com/roobir/f12/internal/waf/attack"
)

const (
	reportEvery = 5 * time.Second
	whenWatched = time.Second // while someone looks at live figures
	renewRetry  = 10 * time.Minute
)

// stay returns when the control host no longer accepts this host, or ctx ends.
func (a *Agent) stay(ctx context.Context) error {
	var c atomic.Pointer[client]
	c.Store(a.id.client())
	defer func() { c.Load().http.CloseIdleConnections() }()
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return a.fetch(ctx, &c) })
	g.Go(func() error { return a.tell(ctx, &c) })
	if a.opt.Blocklist != nil {
		g.Go(func() error { return a.follow(ctx, &c) })
	}
	if a.opt.Attacks != nil {
		g.Go(func() error {
			a.opt.Attacks.Run(ctx, func(ctx context.Context, events []attack.Event) error {
				return c.Load().send(ctx, link.AttackPath, link.Attacks{Events: events}, &struct{}{})
			})
			return ctx.Err()
		})
	}
	g.Go(func() error { a.meter.Run(ctx); return ctx.Err() })
	if a.opt.Requests != nil {
		g.Go(func() error { return a.requests(ctx, &c) })
	}
	return g.Wait()
}

func (a *Agent) fetch(ctx context.Context, c *atomic.Pointer[client]) error {
	problems, retry := &problemLog{}, firstRetry
	for ctx.Err() == nil {
		version, body, err := c.Load().config(ctx, a.proxy.received())
		if err == nil && body != nil {
			err = a.proxy.apply(ctx, version, body, func(ctx context.Context, version string) ([]byte, error) { return c.Load().rules(ctx, version) })
		}
		if errors.Is(err, errShutOut) || ctx.Err() != nil {
			return err
		}
		problems.note(err)
		if err != nil {
			sleep(ctx, retry)
			retry = min(retry*2, lastRetry)
			continue
		}
		retry = firstRetry
	}
	return ctx.Err()
}

// tell reports regularly, and at once when the proxy has judged new settings.
func (a *Agent) tell(ctx context.Context, c *atomic.Pointer[client]) error {
	sampler, renewed := live.NewSampler(a.opt.Machine.AdminSocket), time.Time{}
	p, check := &pulse{}, []string(nil)
	for {
		if a.id.expired() { // cut off for weeks; from here only a new code helps
			return errExpired
		}
		if pki.DueForRenewal(a.id.pair.Leaf) && time.Since(renewed) > renewRetry {
			renewed = time.Now()
			if err := a.renew(ctx, c); errors.Is(err, errShutOut) {
				return err
			} else if err != nil {
				slog.Warn("renewing this host's certificate failed; trying again later", "valid until", a.id.pair.Leaf.NotAfter, "err", err)
			}
		}
		r := a.proxy.report()
		r.Version, r.Engine, r.Started = a.opt.Version, a.opt.Engine, a.started.Unix()
		r.EngineUp, r.Standby, r.Shared = a.opt.Machine.Report(ctx)
		r.Updates, r.Base = a.updatesReport(ctx), a.opt.Base.Status(ctx)
		s := sampler.Sample(ctx) // also while nobody looks: the control host keeps the last minutes
		r.Sample = &s
		a.meter.Connected(s.Open())
		health := a.meter.Health()
		r.Machine = &health
		if len(check) > 0 {
			r.Served = served.Look(ctx, a.opt.HTTPS, check)
		}
		p.into(&r, time.Now())
		var reply link.Reply
		start := time.Now()
		err := c.Load().send(ctx, link.ReportPath, r, &reply)
		if errors.Is(err, errShutOut) {
			return err // fetch logs all other problems
		}
		p.note(start, time.Now(), err)
		watched := reply.Watched
		check = reply.Check
		if err == nil {
			a.update(ctx, reply.Update, c.Load())
			a.tend(ctx, reply.Base)
		}
		if reply.Standby != nil {
			a.opt.Machine.Set(ctx, *reply.Standby)
		}
		every := reportEvery
		if watched || len(check) > 0 || reply.Base != "" || r.Base != nil && r.Base.Job.Running() {
			every = whenWatched
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-a.proxy.judged:
		case <-time.After(every):
		}
	}
}
