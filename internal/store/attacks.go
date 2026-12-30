package store

// Firewall events. They are evidence for a while, not an archive: age, number and size are limited.
// They have their own file, so an attack can neither fill nor lock the database with the settings,
// and backups of that one stay small.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/roobir/f12/internal/waf/attack"
)

const (
	keepAttacks    = 50_000
	keepAttacksFor = 30 * 24 * time.Hour
	maxEventBytes  = 256 << 20

	// EventsFile is the name of the database with firewall events.
	EventsFile = "events.db"
)

const eventsSchema = `CREATE TABLE IF NOT EXISTS attacks (
  id      INTEGER PRIMARY KEY,
  at      INTEGER NOT NULL, -- Unix milliseconds
  site    TEXT NOT NULL,    -- ID of the site
  node    TEXT NOT NULL,    -- host that saw it; empty for the control host itself
  blocked INTEGER NOT NULL, -- 0: would have been blocked, but the site was learning
  dropped INTEGER NOT NULL, -- events lost before this one
  event   TEXT NOT NULL     -- the complete event as JSON
);
CREATE INDEX IF NOT EXISTS attacks_site ON attacks (site, id);
CREATE INDEX IF NOT EXISTS attacks_at ON attacks (at)`

func openEvents(ctx context.Context, dir string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, EventsFile)+pragmas)
	if err != nil {
		return nil, err
	}
	for _, schema := range []string{eventsSchema, trialsSchema, listedSchema, listedIndex} {
		if _, err := db.ExecContext(ctx, schema); err != nil {
			return nil, errors.Join(err, db.Close())
		}
	}
	return db, nil
}

// Attack is a stored event.
type Attack struct {
	ID   int64  `json:"id"`
	Node string `json:"node,omitempty"`
	attack.Event
}

// AttackFilter selects events. Before is the ID to continue from; zero starts with the newest.
type AttackFilter struct {
	Trial   string // a version of the rules: what only they found, while on trial
	Site    string
	Request string // the support ID a visitor got; checked by the caller
	Blocked *bool
	Before  int64
	Limit   int
}

// where selects the site and the page.
func (f AttackFilter) where() (string, []any) {
	where, args := `1 = 1`, []any{}
	if f.Site != "" {
		where, args = where+` AND site = ?`, append(args, f.Site)
	}
	if f.Before != 0 {
		where, args = where+` AND id < ?`, append(args, f.Before)
	}
	return where, args
}

// AddLocalAttacks stores events that this host saw.
func (s *Store) AddLocalAttacks(ctx context.Context, events []attack.Event) error {
	return s.AddAttacks(ctx, "", events)
}

// AddAttacks stores events that a host saw.
func (s *Store) AddAttacks(ctx context.Context, node string, events []attack.Event) error {
	learn := func() {}
	if s.Learned != nil {
		events, learn = s.Learned.Sort(events)
	}
	err := inTx(ctx, s.events, func(tx *txn) error {
		for _, e := range events {
			raw, err := json.Marshal(e)
			if err != nil {
				return err
			}
			if e.Trial != "" {
				if err := addTrial(ctx, tx, node, e, raw); err != nil {
					return err
				}
				continue
			}
			if err := addAttack(ctx, tx, node, e, raw); err != nil {
				return err
			}
		}
		return trimAttacks(ctx, tx, maxEventBytes)
	})
	if err == nil {
		learn()
		s.countBlocked(events)
	}
	return err
}

func addAttack(ctx context.Context, tx *txn, node string, e attack.Event, raw []byte) error {
	columns, args := `at, site, node, blocked, dropped, event`, []any{e.At, e.Site, node, e.Blocked, e.Dropped, string(raw)}
	if tx.postgres { // see its schema
		columns, args = columns+`, request`, append(args, e.Request)
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO attacks (`+columns+`) VALUES (?`+strings.Repeat(`, ?`, len(args)-1)+`)`, args...)
	return err
}

// Attacks lists events, newest first.
func (s *Store) Attacks(ctx context.Context, f AttackFilter) ([]Attack, error) {
	if f.Trial != "" {
		rows, err := s.trials(ctx, f)
		if err != nil {
			return nil, err
		}
		return scanAttacks(rows)
	}
	where, args := f.where()
	if f.Request != "" && s.events.postgres {
		where, args = where+` AND request = ?`, append(args, f.Request)
	} else if f.Request != "" {
		where, args = where+` AND event LIKE ?`, append(args, `%"request":"`+f.Request+`"%`)
	}
	if f.Blocked != nil {
		where, args = where+` AND blocked = ?`, append(args, *f.Blocked)
	}
	rows, err := s.events.QueryContext(ctx, `SELECT id, node, event FROM attacks WHERE `+where+` ORDER BY id DESC LIMIT ?`, append(args, f.Limit)...)
	if err != nil {
		return nil, err
	}
	return scanAttacks(rows)
}
