package store

// Figures over time: how busy sites and hosts were. They have a file of their own, because they are written every
// minute, can be lost without harm, and must not make backups of the settings larger.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"path/filepath"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/roobir/f12/internal/waf/attack"
)

// FiguresFile is the name of the database with figures over time.
const FiguresFile = "history.db"

// BIGINT, because this is also the schema for PostgreSQL.
const figuresSchema = `CREATE TABLE IF NOT EXISTS figures (
  step    BIGINT NOT NULL, -- seconds that a row stands for
  subject TEXT   NOT NULL, -- see package history
  at      BIGINT NOT NULL, -- where the step begins, in Unix seconds
  figures TEXT   NOT NULL, -- JSON
  PRIMARY KEY (step, subject, at)
)`

const figuresIndex = `CREATE INDEX IF NOT EXISTS figures_at ON figures (step, at)`

// FigureRow is what is known of one subject for one step.
type FigureRow struct {
	Step    int64
	Subject string
	At      int64
	Figures string
}

// openFigures starts again with an empty file if the old one is damaged: F12 has to run without its past, too.
func openFigures(ctx context.Context, dir string) (*sql.DB, error) {
	path := filepath.Join(dir, FiguresFile)
	open := func() (*sql.DB, error) {
		// A power failure may cost the last minutes, which is better than waiting for the disk every time.
		db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_txlock=immediate")
		if err != nil {
			return nil, err
		}
		for _, q := range []string{figuresSchema, figuresIndex} {
			if _, err := db.ExecContext(ctx, q); err != nil {
				return nil, errors.Join(err, db.Close())
			}
		}
		return db, nil
	}
	db, err := open()
	var broken *sqlite.Error
	if !errors.As(err, &broken) || broken.Code() != sqlite3.SQLITE_CORRUPT && broken.Code() != sqlite3.SQLITE_NOTADB {
		return db, err // a full disk, for example, is no reason to give the past up
	}
	slog.Error("the figures over time cannot be read, so they start again; the old file ends in .damaged", "err", err)
	for _, end := range []string{"-wal", "-shm", ""} {
		if err := os.Rename(path+end, path+".damaged"+end); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return open()
}

// SaveFigures writes rows, in place of older ones for the same step.
func (s *Store) SaveFigures(ctx context.Context, rows []FigureRow) error {
	return inTx(ctx, s.figures, func(tx *txn) error {
		for _, r := range rows {
			if _, err := tx.ExecContext(ctx, `INSERT INTO figures (step, subject, at, figures) VALUES (?, ?, ?, ?)
				ON CONFLICT (step, subject, at) DO UPDATE SET figures = excluded.figures`, r.Step, r.Subject, r.At, r.Figures); err != nil {
				return err
			}
		}
		return nil
	})
}

// Figures reads one subject from a moment on and before another, oldest first.
func (s *Store) Figures(ctx context.Context, step int64, subject string, from, to int64) ([]FigureRow, error) {
	return s.figureRows(ctx, `SELECT step, subject, at, figures FROM figures WHERE step = ? AND subject = ? AND at >= ? AND at < ? ORDER BY at`, step, subject, from, to)
}

// AllFigures reads every subject.
func (s *Store) AllFigures(ctx context.Context, step, from, to int64) ([]FigureRow, error) {
	return s.figureRows(ctx, `SELECT step, subject, at, figures FROM figures WHERE step = ? AND at >= ? AND at < ? ORDER BY at`, step, from, to)
}

func (s *Store) figureRows(ctx context.Context, q string, args ...any) ([]FigureRow, error) {
	rows, err := s.figures.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FigureRow{}
	for rows.Next() {
		var r FigureRow
		if err := rows.Scan(&r.Step, &r.Subject, &r.At, &r.Figures); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// FiguresSpan returns the first and the last moment that a subject has; both are 0 without any.
func (s *Store) FiguresSpan(ctx context.Context, step int64, subject string) (first, last int64, err error) {
	err = s.figures.QueryRowContext(ctx, `SELECT COALESCE(MIN(at), 0), COALESCE(MAX(at), 0) FROM figures WHERE step = ? AND subject = ?`, step, subject).Scan(&first, &last)
	return first, last, err
}

// TrimFigures removes the rows of a step from before a moment, and more of the oldest while there are too many.
func (s *Store) TrimFigures(ctx context.Context, step, before, most int64) error {
	return inTx(ctx, s.figures, func(tx *txn) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM figures WHERE step = ? AND at < ?`, step, before); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM figures WHERE step = ? AND at <= (SELECT at FROM figures WHERE step = ? ORDER BY at DESC LIMIT 1 OFFSET ?)`, step, step, most)
		return err
	})
}

// DropFigures removes everything from a moment on.
func (s *Store) DropFigures(ctx context.Context, from int64) error {
	_, err := s.figures.ExecContext(ctx, `DELETE FROM figures WHERE at >= ?`, from)
	return err
}

// countBlocked tells the history about attacks that did not get through.
func (s *Store) countBlocked(events []attack.Event) {
	for _, e := range events {
		if e.Blocked && e.Trial == "" && s.Blocked != nil {
			s.Blocked(e.Site, 1)
		}
	}
}
