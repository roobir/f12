package store

// What a control host asks the database about its turn.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"
)

const forgetAfter = time.Hour // a control host that is gone

// ask reports to the others and takes the lease if it is free. Otherwise it names its holder.
func (c *Cluster) ask(ctx context.Context) (term int64, active string, err error) {
	ctx, cancel := context.WithTimeout(ctx, c.pace.ask)
	defer cancel()
	if !c.ready {
		if err := c.prepare(ctx); err != nil {
			return 0, "", err
		}
		c.ready = true
	}
	if err := c.present(ctx); err != nil {
		return 0, "", err
	}
	err = c.db.QueryRowContext(ctx, `UPDATE lease SET term = term + 1, holder = $1, ends_at = clock_timestamp() + $2 * interval '1 second'
		WHERE ends_at < clock_timestamp() RETURNING term`, c.id, c.pace.lease.Seconds()).Scan(&term)
	if errors.Is(err, sql.ErrNoRows) {
		err = c.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT name FROM control_hosts WHERE id = lease.holder), 'another host') FROM lease`).Scan(&active)
	}
	return term, active, err
}

// prepare creates the tables that must exist before anyone can be active. PostgreSQL runs
// statements that arrive together as one transaction.
func (c *Cluster) prepare(ctx context.Context) error {
	if err := checkServer(ctx, c.db); err != nil {
		return err
	}
	_, err := c.db.ExecContext(ctx, `SELECT pg_advisory_xact_lock(4676914); -- hosts that start together would both create them
		CREATE TABLE IF NOT EXISTS lease (one BIGINT PRIMARY KEY CHECK (one = 1), term BIGINT NOT NULL, holder TEXT NOT NULL, ends_at TIMESTAMPTZ NOT NULL);
		CREATE TABLE IF NOT EXISTS fence (one BIGINT PRIMARY KEY CHECK (one = 1), term BIGINT NOT NULL);
		CREATE TABLE IF NOT EXISTS control_hosts (id TEXT PRIMARY KEY, name TEXT NOT NULL, version TEXT NOT NULL, seen_at TIMESTAMPTZ NOT NULL);
		INSERT INTO lease VALUES (1, 0, '', '-infinity') ON CONFLICT DO NOTHING;
		INSERT INTO fence VALUES (1, 0) ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	_, err = c.db.ExecContext(ctx, `DELETE FROM control_hosts WHERE name = $1`, c.name) // from before a restart
	return err
}

// present tells the others that this host is there.
func (c *Cluster) present(ctx context.Context) error {
	_, err := c.db.ExecContext(ctx, `INSERT INTO control_hosts (id, name, version, seen_at) VALUES ($1, $2, $3, clock_timestamp())
		ON CONFLICT (id) DO UPDATE SET seen_at = excluded.seen_at`, c.id, c.name, c.version)
	return err
}

// takeOver shuts out the previous holder. It waits for a change that one has just begun.
func (c *Cluster) takeOver(ctx context.Context, term int64) error {
	res, err := c.db.ExecContext(ctx, `UPDATE fence SET term = $1 WHERE term < $1`, term)
	if err := affected(res, err, ErrNotActive); err != nil {
		return err
	}
	_, err = c.db.ExecContext(ctx, `DELETE FROM control_hosts WHERE seen_at < clock_timestamp() - $1 * interval '1 second'`, forgetAfter.Seconds())
	return err
}

func (c *Cluster) renew(ctx context.Context, term int64) error {
	ctx, cancel := context.WithTimeout(ctx, c.pace.ask)
	defer cancel()
	res, err := c.db.ExecContext(ctx, `UPDATE lease SET ends_at = clock_timestamp() + $1 * interval '1 second' WHERE term = $2`, c.pace.lease.Seconds(), term)
	if err := affected(res, err, ErrNotActive); err != nil {
		return err
	}
	return c.present(ctx)
}

func (c *Cluster) reachable(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, c.pace.ask)
	defer cancel()
	return c.db.PingContext(ctx) == nil
}

// release lets another host take over at once, for example during an update of this one.
func (c *Cluster) release(ctx context.Context, term int64) {
	ctx, cancel := context.WithTimeout(ctx, c.pace.ask)
	defer cancel()
	if _, err := c.db.ExecContext(ctx, `UPDATE lease SET ends_at = '-infinity' WHERE term = $1`, term); err != nil {
		slog.Warn("could not hand over; another control host takes over when the lease ends", "err", err)
	}
}

// enter begins a change: it waits for the one before and makes sure that this host may make it.
// Should the host vanish now, PostgreSQL ends the transaction soon, so that others can go on.
func (d *database) enter(ctx context.Context, tx *txn) error {
	q := `SELECT term, set_config('idle_in_transaction_session_timeout', '15000', TRUE) FROM fence`
	if !d.events {
		q += ` FOR NO KEY UPDATE`
	}
	var term int64
	var timeout string
	if err := tx.QueryRowContext(ctx, q).Scan(&term, &timeout); err != nil {
		return err
	}
	if d.term != 0 && d.term != term {
		return ErrNotActive
	}
	return nil
}

// ControlHost is a host that is active or ready to take over.
type ControlHost struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Active  bool   `json:"active"`
	Online  bool   `json:"online"`
	SeenAt  int64  `json:"seenAt"`
}

// ControlHosts lists the control hosts of the last hour. With SQLite there is only this one, and
// the list is empty.
func (s *Store) ControlHosts(ctx context.Context) ([]ControlHost, error) {
	out := []ControlHost{}
	if !s.db.postgres {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT h.name, h.version, h.id = l.holder, h.seen_at > clock_timestamp() - interval '15 seconds', EXTRACT(EPOCH FROM h.seen_at)::bigint
		FROM control_hosts h, lease l WHERE h.seen_at > clock_timestamp() - interval '1 hour' ORDER BY 3 DESC, h.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var h ControlHost
		if err := rows.Scan(&h.Name, &h.Version, &h.Active, &h.Online, &h.SeenAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
