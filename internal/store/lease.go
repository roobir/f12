package store

// Several control hosts, one of them active. The active one holds a lease in the database, which it
// has to renew. When it stops doing so, another one takes over.
//
// A lease alone is not enough: a host that was frozen for a minute still believes it is active. So
// every turn has a number, its term. Whoever takes over writes the next number into the table
// "fence", and each change first checks that the number is still its own.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/secrets"
)

// The times fit together: a host gives up before others may take over.
type pace struct{ lease, renew, giveUp, ask time.Duration }

var usualPace = pace{lease: 15 * time.Second, renew: 3 * time.Second, giveUp: 10 * time.Second, ask: 3 * time.Second}

// Cluster is this control host as one of several on the same database.
type Cluster struct {
	server  Postgres
	box     *secrets.Box
	db      *sql.DB // of its own, so a busy F12 can still renew its lease
	id      string  // of this process
	name    string
	version string
	ready   bool // the tables for the lease exist
	pace    pace
}

// Join prepares to take turns. It does not connect yet: the database may well start later.
func Join(p Postgres, box *secrets.Box, name, version string) (*Cluster, error) {
	db, err := p.pool(2)
	if err != nil {
		return nil, err
	}
	return &Cluster{server: p, box: box, db: db, id: uuid.NewString(), name: name, version: version, pace: usualPace}, nil
}

// Close ends the connection.
func (c *Cluster) Close() error { return c.db.Close() }

// Lead waits until it is this host's turn and runs work, again after every turn, until ctx ends or
// work fails for a reason of its own. The context of work ends with the turn.
func (c *Cluster) Lead(ctx context.Context, work func(context.Context, *Store) error) error {
	for {
		term, err := c.awaitTurn(ctx)
		if err != nil {
			return nil //nolint:nilerr // F12 is stopping
		}
		err = c.turn(ctx, term, func(ctx context.Context, s *Store) error {
			slog.Info("this control host is active now", "term", term)
			if err := s.prepare(ctx, ""); err != nil {
				return err
			}
			return work(ctx, s)
		})
		if ctx.Err() != nil || (err != nil && !errors.Is(err, ErrNotActive) && c.reachable(ctx)) {
			return err
		}
		slog.Warn("waiting for another turn", "reason", err)
	}
}

// awaitTurn only fails when ctx ends.
func (c *Cluster) awaitTurn(ctx context.Context) (int64, error) {
	said := ""
	for {
		term, active, err := c.ask(ctx)
		if term > 0 {
			return term, nil
		}
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		now := "waiting for " + active
		if err != nil {
			now = err.Error()
		}
		if now != said { // once, not every three seconds
			said = now
			if err != nil {
				slog.Error("cannot use the database; trying again", "err", err)
			} else {
				slog.Info("another control host is active; this one takes over if it fails", "active", active)
			}
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(c.pace.renew):
		}
	}
}

// turn does the work of the active host until it loses the lease.
func (c *Cluster) turn(ctx context.Context, term int64, work func(context.Context, *Store) error) error {
	ctx, end := context.WithCancelCause(ctx)
	held := make(chan struct{})
	go func() { defer close(held); c.hold(ctx, term, end) }()
	defer func() { end(nil); <-held; c.release(context.WithoutCancel(ctx), term) }()

	s, err := c.server.store(c.box, term)
	if err != nil {
		return err
	}
	err = c.takeOver(ctx, term)
	if err == nil {
		err = work(ctx, s)
	}
	if err := s.Close(); err != nil {
		slog.Error("close the database", "err", err)
	}
	if cause := context.Cause(ctx); errors.Is(cause, ErrNotActive) {
		return cause
	}
	return err
}

// hold renews the lease until ctx ends, and ends the turn if that no longer works.
func (c *Cluster) hold(ctx context.Context, term int64, end context.CancelCauseFunc) {
	good := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(c.pace.renew):
		}
		asked := time.Now()
		err := c.renew(ctx, term)
		if err == nil {
			good = asked
		} else if errors.Is(err, ErrNotActive) || time.Since(good) > c.pace.giveUp-c.pace.ask {
			end(fmt.Errorf("%w: renew the lease: %w", ErrNotActive, err))
			return
		}
	}
}
