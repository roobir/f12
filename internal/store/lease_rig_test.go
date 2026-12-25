package store

// Control hosts for tests, with shorter leases.

import (
	"context"
	"testing"
	"time"

	"github.com/roobir/f12/internal/store/pgtest"
)

const patience = 40 * time.Second

func member(t *testing.T, dir, name string) *Cluster {
	t.Helper()
	c, err := Join(Postgres{URL: pgtest.URL(t, dir), Password: pgtest.Password}, box(t, 'a'), name, "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	c.pace = pace{lease: 6 * time.Second, renew: 200 * time.Millisecond, giveUp: 5 * time.Second, ask: 2 * time.Second}
	t.Cleanup(func() { c.Close() })
	return c
}

type turn struct {
	*Store
	ctx context.Context
}

// start lets a host wait for its turns.
func start(t *testing.T, c *Cluster) (turns chan turn, stop context.CancelFunc, end chan error) {
	t.Helper()
	ctx, stop := context.WithCancel(context.WithoutCancel(t.Context()))
	turns, end = make(chan turn), make(chan error, 1)
	go func() {
		end <- c.Lead(ctx, func(ctx context.Context, s *Store) error {
			select {
			case turns <- turn{Store: s, ctx: ctx}:
			case <-ctx.Done():
			}
			<-ctx.Done()
			return nil
		})
	}()
	t.Cleanup(func() { stop(); <-end; close(end) })
	return turns, stop, end
}

func lead(t *testing.T, c *Cluster) *Store {
	t.Helper()
	turns, _, end := start(t, c)
	select {
	case s := <-turns:
		return s.Store
	case err := <-end:
		end <- err
		t.Fatal(err)
	case <-time.After(patience):
		t.Fatal("no turn")
	}
	return nil
}

func next(t *testing.T, turns chan turn) turn {
	t.Helper()
	select {
	case s := <-turns:
		return s
	case <-time.After(patience):
		t.Fatal("nobody took over")
	}
	return turn{}
}

func (turn) server(t *testing.T, dir string) Postgres {
	return Postgres{URL: pgtest.URL(t, dir), Password: pgtest.Password}
}
