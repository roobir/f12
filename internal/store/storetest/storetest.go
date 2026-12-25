// Package storetest opens databases for the tests of other packages: SQLite, or PostgreSQL as
// package pgtest describes.
package storetest

import (
	"context"
	"testing"

	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/pgtest"
)

// Open opens the database that belongs to dir, creating it as needed.
func Open(t testing.TB, dir string, box *secrets.Box) *store.Store {
	t.Helper()
	if !pgtest.Wanted() {
		s, err := store.Open(t.Context(), dir, box)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() }) //nolint:errcheck // a test is over
		return s
	}
	c, err := store.Join(store.Postgres{URL: pgtest.URL(t, dir), Password: pgtest.Password}, box, "test", "0.0.0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.WithoutCancel(t.Context()))
	opened, ended := make(chan *store.Store, 1), make(chan error, 1)
	go func() {
		ended <- c.Lead(ctx, func(ctx context.Context, s *store.Store) error { opened <- s; <-ctx.Done(); return nil })
	}()
	t.Cleanup(func() { stop(); <-ended; c.Close() }) //nolint:errcheck // the same
	select {
	case s := <-opened:
		return s
	case err := <-ended:
		ended <- err
		t.Fatal(err)
		return nil
	}
}
