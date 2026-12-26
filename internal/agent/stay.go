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
	sampler, watched, renewed := live.NewSampler(a.opt.Machine.AdminSocket), false, time.Time{}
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
		r.Updates = a.updatesReport(ctx)
		if watched {
			s := sampler.Sample(ctx)
			r.Sample = &s
		}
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
		watched, check = reply.Watched, reply.Check
		if err == nil {
			a.update(ctx, reply.Update, c.Load())
		}
		if reply.Standby != nil {
			a.opt.Machine.Set(ctx, *reply.Standby)
		}
		every := reportEvery
		if watched || len(check) > 0 {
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

// renew replaces key and certificate. The old ones stay in use if anything goes wrong.
func (a *Agent) renew(ctx context.Context, c *atomic.Pointer[client]) error {
	key, csr, err := request()
	if err != nil {
		return err
	}
	var got link.Certificate
	if err := c.Load().send(ctx, link.RenewPath, link.RenewRequest{Request: csr}, &got); err != nil {
		return err
	}
	id, err := next(a.id.Address, a.id.CodeHash, key, got)
	if err != nil {
		return err
	}
	if err := id.save(a.opt.DataDir); err != nil {
		return err
	}
	a.id = id
	old := c.Swap(id.client())
	old.http.CloseIdleConnections()
	slog.Info("renewed this host's certificate", "valid until", id.pair.Leaf.NotAfter)
	return nil
}
