package agent

// The list of blocked addresses comes from the control host, which alone talks to CrowdSec.

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/roobir/f12/internal/blocklist"
)

// listRetry is slow, because a list from before an outage keeps working.
const listRetry = 15 * time.Second

// follow keeps the list up to date. Problems are not logged here: fetch has the same ones.
func (a *Agent) follow(ctx context.Context, c *atomic.Pointer[client]) error {
	have := ""
	for ctx.Err() == nil {
		version, body, err := c.Load().blocklist(ctx, have)
		if errors.Is(err, errShutOut) {
			return err
		}
		if err == nil && body != nil {
			var list blocklist.List
			if list, err = blocklist.Decode(body); err == nil {
				a.opt.Blocklist.Set(list)
				have = version
			} else {
				slog.Warn("the blocked addresses stay as they are; update this host", "err", err)
			}
		}
		if err != nil {
			sleep(ctx, listRetry)
		}
	}
	return ctx.Err()
}
