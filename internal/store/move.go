package store

// Moving from SQLite to PostgreSQL. Everything happens in one transaction: it is copied, read back,
// compared, and every secret is decrypted. Only then it becomes visible. SQLite only gets a note
// beside it, so that nobody starts the old installation by accident and changes both. The note comes
// first: an old installation that refuses to start is a nuisance, but two that differ are a loss.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/secrets"
)

// Move says what to do beyond the settings, users, certificates, history and hosts.
type Move struct {
	Events bool // also what the attack filter found
	Check  bool // do everything, then undo it

	copied func(table string) // for tests; "" stands for the note
}

// Moved counts what was copied.
type Moved struct {
	Table string
	Rows  int
}

// ErrUnsure means that the connection broke while the move became final.
var ErrUnsure = errors.New("the connection broke at the last moment, and it is not known whether everything was moved")

// errRehearsal undoes a move that went well.
var errRehearsal = errors.New("only a check")

// MoveTo copies the SQLite database in dir. F12 must not be running on it.
func MoveTo(ctx context.Context, dir string, p Postgres, box *secrets.Box, name, version string, m Move) (out []Moved, err error) {
	from, err := openSource(ctx, dir, box)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, from.Close()) }()
	c, err := Join(p, box, name, version)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, c.Close()) }()
	noted := false
	err = c.once(ctx, func(ctx context.Context, to *Store) error {
		return to.tx(ctx, func(tx *txn) error {
			if out, err = from.copyTo(ctx, tx, m); err != nil {
				return err
			}
			if m.Check {
				return errRehearsal
			}
			noted = true
			err := leaveNote(dir, p.URL)
			if m.copied != nil {
				m.copied("")
			}
			return err
		})
	})
	if errors.Is(err, errRehearsal) {
		return out, nil
	}
	if err != nil && noted {
		err = settle(context.WithoutCancel(ctx), dir, p, box, err)
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// settle finds out what became of a move whose end reported err.
func settle(ctx context.Context, dir string, p Postgres, box *secrets.Box, err error) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	to, err2 := p.store(box, 0)
	if err2 != nil {
		return errors.Join(err, err2)
	}
	defer to.Close() //nolint:errcheck // it only reads
	moved := false
	err2 = to.tx(ctx, func(tx *txn) (err error) { // which waits for the end of the other transaction
		moved, err = hasInstallation(ctx, tx)
		return err
	})
	switch {
	case err2 != nil:
		return fmt.Errorf("%w: look at the database before you start either: %w", ErrUnsure, errors.Join(err, err2))
	case moved:
		return nil
	}
	return errors.Join(err, os.Remove(filepath.Join(dir, movedFile)))
}

func hasInstallation(ctx context.Context, tx *txn) (there bool, err error) {
	err = tx.QueryRowContext(ctx, `SELECT to_regclass('schema_info') IS NOT NULL`).Scan(&there)
	return there, err
}

// once does work if no other control host is active, without preparing the database for it.
func (c *Cluster) once(ctx context.Context, work func(context.Context, *Store) error) error {
	term, active, err := c.ask(ctx)
	if err != nil {
		return err
	}
	if term == 0 {
		return fmt.Errorf("the control host %s is using this database", active)
	}
	return c.turn(ctx, term, work)
}

// openSource opens the database without changing it.
func openSource(ctx context.Context, dir string, box *secrets.Box) (*Store, error) {
	if err := CheckMoved(dir); err != nil {
		return nil, err
	}
	settings, err := sql.Open("sqlite", "file:"+filepath.Join(dir, File)+pragmas)
	if err != nil {
		return nil, err
	}
	s := &Store{db: &database{DB: settings}, box: box}
	events, err := openEvents(ctx, dir)
	if err != nil {
		return nil, errors.Join(err, settings.Close())
	}
	s.events = &database{DB: events, events: true}
	figures, err := openFigures(ctx, dir)
	if err != nil {
		return nil, errors.Join(err, events.Close(), settings.Close())
	}
	s.figures = &database{DB: figures, events: true}
	have, err := s.readable(ctx, SchemaVersion())
	if err == nil && have != SchemaVersion() {
		err = fmt.Errorf("the database has schema %d instead of %d; start this version of F12 on it once, then stop it", have, SchemaVersion())
	}
	if err == nil {
		_, err = s.Secret(ctx, keyCheck)
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("the old database: %w", err), s.Close())
	}
	return s, nil
}
