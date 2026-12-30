// Package store persists F12's state. Configuration objects are kept as validated JSON
// documents keyed by kind and ID: they are always loaded and frozen as a whole. Operational
// data (users, sessions, snapshots, certificates, audit) has its own tables.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"

	_ "modernc.org/sqlite" // pure Go driver, so the binary stays static

	"github.com/roobir/f12/internal/learn"
	"github.com/roobir/f12/internal/secrets"
)

// ErrNotFound means no row has the requested key.
var ErrNotFound = errors.New("not found")

// ErrConflict means the object changed since the caller read it.
var ErrConflict = errors.New("someone else changed this; reload and try again")

// Store is the database plus the box that encrypts secret columns.
type Store struct {
	db     *database
	events *database // see attacks.go
	// figures is the same as events with PostgreSQL; see figures.go.
	figures *database
	box     *secrets.Box
	dir     string // for copies; empty with PostgreSQL
	// Learned takes out of new events what is no attack. Set it before the first one.
	Learned *learn.Recorder
	// Blocked hears of requests that were blocked. Set it before the first one, too.
	Blocked func(site string, requests int)
}

// File is the name of the SQLite database in the data directory.
const File = "f12.db"

const pragmas = "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(FULL)&_txlock=immediate"

// Open opens the SQLite database in dir, creating or migrating it as needed.
func Open(ctx context.Context, dir string, box *secrets.Box) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, File)+pragmas)
	if err != nil {
		return nil, err
	}
	s := &Store{db: &database{DB: db}, box: box, dir: dir}
	if err := s.prepare(ctx, dir); err != nil {
		return nil, errors.Join(fmt.Errorf("open database: %w", err), db.Close())
	}
	events, err := openEvents(ctx, dir)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open firewall events: %w", err), db.Close())
	}
	s.events = &database{DB: events, events: true}
	figures, err := openFigures(ctx, dir)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open the figures over time: %w", err), events.Close(), db.Close())
	}
	s.figures = &database{DB: figures, events: true}
	return s, nil
}

// prepare brings the schema up to date. dir is only for SQLite.
func (s *Store) prepare(ctx context.Context, dir string) error {
	if err := s.migrate(ctx, dir, migrations()); err != nil {
		return err
	}
	if s.db.postgres { // SQLite has a file of its own for this, see openEvents
		for _, q := range []string{listedSchema, listedIndex, figuresSchema, figuresIndex} {
			if _, err := s.db.ExecContext(ctx, q); err != nil {
				return err
			}
		}
	}
	return s.checkKey(ctx)
}

const keyCheck = "key-check"

// checkKey fails before anything is written if the encryption key does not match this database.
func (s *Store) checkKey(ctx context.Context) error {
	_, err := s.Secret(ctx, keyCheck)
	if errors.Is(err, ErrNotFound) {
		return s.SetSecret(ctx, keyCheck, []byte("ok"))
	} else if err != nil {
		return errors.New("the encryption key does not belong to this database; restore the original key")
	}
	return nil
}

// Close closes the databases.
func (s *Store) Close() error {
	err := errors.Join(s.db.Close(), s.events.Close())
	if s.figures != s.events {
		err = errors.Join(err, s.figures.Close())
	}
	return err
}

func (s *Store) tx(ctx context.Context, fn func(*txn) error) error { return inTx(ctx, s.db, fn) }

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func affected(res sql.Result, err error, none error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n > 0 {
		return err
	}
	return none
}
