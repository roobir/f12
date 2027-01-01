package control

// The key for encrypted persistence cookies.

import (
	"context"
	"slices"

	"github.com/roobir/f12/internal/model"
)

// cookieKey returns nothing while no pool encrypts its cookie, so that no key is made for nothing.
func (c *Controller) cookieKey(ctx context.Context, cfg *model.Config) ([]byte, error) {
	if !slices.ContainsFunc(cfg.Pools, func(p model.Pool) bool { return p.Persistence.Encrypted }) {
		return nil, nil
	}
	return c.store.CookieKey(ctx)
}
