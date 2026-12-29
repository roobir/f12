package agent

// The next certificate of this host.

import (
	"context"
	"log/slog"
	"sync/atomic"

	"github.com/roobir/f12/internal/link"
)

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
