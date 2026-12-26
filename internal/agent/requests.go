package agent

// Passing on what visitors asked for. The control host sends it to a syslog server; nothing is stored here.

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/link"
)

func (a *Agent) requests(ctx context.Context, c *atomic.Pointer[client]) error {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	failing := false
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
		batch, dropped := a.opt.Requests.Take(access.MaxBatch)
		if len(batch) == 0 && dropped == 0 {
			continue
		}
		err := c.Load().send(ctx, link.AccessPath, link.Requests{Requests: batch, Dropped: dropped}, &struct{}{})
		if err != nil {
			a.opt.Requests.Add(dropped + int64(len(batch))) // too many to keep for later
		}
		if err != nil && !failing && ctx.Err() == nil {
			slog.Warn("requests of visitors cannot be passed on; they are only counted", "err", err)
		}
		failing = err != nil
	}
}
