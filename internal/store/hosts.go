package store

// Hosts that carry traffic, and the one-time codes with which they join.

import (
	"context"
	"errors"
	"time"
)

// Host is an F12 host other than the control host itself.
type Host struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Group     string `json:"group"`
	Automatic bool   `json:"automatic"`
	Version   string `json:"version"`
	Engine    string `json:"engine"`
	CreatedAt int64  `json:"createdAt"`
	LastSeen  int64  `json:"lastSeen"`
}

// JoinCode lets one host join under a name chosen by the administrator. Only a hash is stored.
type JoinCode struct {
	Name      string `json:"name"`
	Hash      string `json:"-"`
	Group     string `json:"group"`
	Automatic bool   `json:"-"`
	ExpiresAt int64  `json:"expiresAt"`
}

const hostColumns = `id, name, host_group, automatic, version, engine, created_at, last_seen`

func scanHost(row interface{ Scan(...any) error }) (*Host, error) {
	var h Host
	return &h, notFound(row.Scan(&h.ID, &h.Name, &h.Group, &h.Automatic, &h.Version, &h.Engine, &h.CreatedAt, &h.LastSeen))
}

// Host finds a host by ID. A removed host is not found, which is what shuts it out.
func (s *Store) Host(ctx context.Context, id string) (*Host, error) {
	return scanHost(s.db.QueryRowContext(ctx, `SELECT `+hostColumns+` FROM hosts WHERE id = ?`, id))
}

// Hosts lists all hosts by name.
func (s *Store) Hosts(ctx context.Context) ([]Host, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+hostColumns+` FROM hosts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Host{}
	for rows.Next() {
		h, err := scanHost(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *h)
	}
	return out, rows.Err()
}

// SeenHost records the versions and time of a host's last report.
func (s *Store) SeenHost(ctx context.Context, id, version, engine string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE hosts SET version = ?, engine = ?, last_seen = ? WHERE id = ?`, version, engine, time.Now().Unix(), id)
	return err
}

// DeleteHost shuts a host out for good.
func (s *Store) DeleteHost(ctx context.Context, id string) error {
	return s.tx(ctx, func(tx *txn) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM standby WHERE host = ?`, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM hosts WHERE id = ?`, id)
		return affected(res, err, ErrNotFound)
	})
}

// PutJoinCode stores a code and returns ErrConflict if a host already has the name. The automatic
// host may join again under its own name, because its volume can get lost.
func (s *Store) PutJoinCode(ctx context.Context, c JoinCode) error {
	res, err := s.db.ExecContext(ctx, `INSERT INTO join_codes (name, hash, host_group, automatic, expires_at)
		SELECT ?, ?, ?, ?, ? WHERE NOT EXISTS (SELECT 1 FROM hosts WHERE name = ? AND NOT (automatic AND ?))
		ON CONFLICT (name) DO UPDATE SET hash = excluded.hash, host_group = excluded.host_group, automatic = excluded.automatic, expires_at = excluded.expires_at`,
		c.Name, c.Hash, c.Group, c.Automatic, c.ExpiresAt, c.Name, c.Automatic)
	return affected(res, err, ErrConflict)
}

// JoinCodes lists the codes that still work.
func (s *Store) JoinCodes(ctx context.Context) ([]JoinCode, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, host_group, automatic, expires_at FROM join_codes WHERE expires_at > ? ORDER BY name`, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []JoinCode{}
	for rows.Next() {
		var c JoinCode
		if err := rows.Scan(&c.Name, &c.Group, &c.Automatic, &c.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CodeWorks returns ErrNotFound for a wrong, used or expired code. It lets the caller turn strangers
// away before doing expensive work; only Join decides.
func (s *Store) CodeWorks(ctx context.Context, hash string) error {
	var one int
	return notFound(s.db.QueryRowContext(ctx, `SELECT 1 FROM join_codes WHERE hash = ? AND expires_at > ?`, hash, time.Now().Unix()).Scan(&one))
}

// Join uses up a code and adds the host in one step, so a code can never admit two. It fills in
// the host's name and group, and returns ErrNotFound for a wrong, used or expired code.
func (s *Store) Join(ctx context.Context, hash string, h *Host) error {
	return s.tx(ctx, func(tx *txn) error {
		err := tx.QueryRowContext(ctx, `DELETE FROM join_codes WHERE hash = ? AND expires_at > ? RETURNING name, host_group, automatic`,
			hash, time.Now().Unix()).Scan(&h.Name, &h.Group, &h.Automatic)
		if err != nil {
			return notFound(err)
		}
		if h.Automatic { // it replaces its former self
			if _, err := tx.ExecContext(ctx, `DELETE FROM hosts WHERE name = ? AND automatic`, h.Name); err != nil {
				return err
			}
		}
		now := time.Now().Unix()
		res, err := tx.ExecContext(ctx, `INSERT INTO hosts (`+hostColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (name) DO NOTHING`,
			h.ID, h.Name, h.Group, h.Automatic, h.Version, h.Engine, now, now)
		return affected(res, err, ErrConflict)
	})
}

// EnsureSecret returns a secret, or stores and returns the one that create makes.
func (s *Store) EnsureSecret(ctx context.Context, name string, create func() ([]byte, error)) ([]byte, error) {
	value, err := s.Secret(ctx, name)
	if !errors.Is(err, ErrNotFound) {
		return value, err
	}
	if value, err = create(); err != nil {
		return nil, err
	}
	return value, s.SetSecret(ctx, name, value)
}
