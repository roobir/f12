package app

// The first start, before there is an administrator.

import (
	"context"
	"log/slog"

	"github.com/roobir/f12/internal/api"
	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

// firstRunToken prints a one-time code until the first administrator exists.
func firstRunToken(ctx context.Context, st *store.Store) (*api.Setup, error) {
	done, err := st.HasUsers(ctx)
	if err != nil {
		return nil, err
	}
	setup := &api.Setup{Token: auth.Token()}
	if !done {
		slog.Warn("F12 is not set up yet: open the administration page and enter this code", "code", setup.Token)
	}
	return setup, nil
}
