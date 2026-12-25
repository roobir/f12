package store

// Schema versions. A migration in a MINOR release may only add; the previous MINOR release must
// keep working on the result, because a failed update puts it back in charge (see the SemVer
// contract in docs/phase-0-design.md).

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

//go:embed migrations/*.sql migrations/postgres/*.sql
var migrationFiles embed.FS

// migration brings the schema to version. minReader is the oldest schema version whose code can
// still work with the result; raising it is a breaking change and needs a MAJOR release.
type migration struct {
	version, minReader int
	sql                string
	postgres           string // empty for the versions that never ran there
}

func migrations() []migration {
	return []migration{
		{version: 1, minReader: 1, sql: migrationFile("0001_init.sql")},
		{version: 2, minReader: 1, sql: migrationFile("0002_user_management.sql")},
		{version: 3, minReader: 1, sql: migrationFile("0003_hosts.sql")},
		{version: 4, minReader: 1, sql: migrationFile("0004_second_factor.sql")},
		{version: 5, minReader: 1, sql: migrationFile("0005_rulepacks.sql"), postgres: migrationFile("postgres/0005_init.sql")},
		{version: 6, minReader: 1, sql: migrationFile("0006_admin_sign_in.sql"), postgres: migrationFile("postgres/0006_admin_sign_in.sql")},
		{version: 7, minReader: 1, sql: migrationFile("0007_incidents.sql"), postgres: migrationFile("postgres/0007_incidents.sql")},
		{version: 8, minReader: 1, sql: migrationFile("0008_key_kind.sql"), postgres: migrationFile("postgres/0008_key_kind.sql")},
		{version: 9, minReader: 1, sql: migrationFile("0009_standby.sql"), postgres: migrationFile("postgres/0009_standby.sql")},
	}
}

// SchemaVersion is the schema this version of F12 writes.
func SchemaVersion() int {
	all := migrations()
	return all[len(all)-1].version
}

func migrationFile(name string) string {
	body, err := migrationFiles.ReadFile("migrations/" + name)
	if err != nil {
		panic(err) // embedded at build time, so this cannot depend on the environment
	}
	return string(body)
}

const schemaInfo = `CREATE TABLE IF NOT EXISTS schema_info (one INTEGER PRIMARY KEY CHECK (one = 1), version INTEGER NOT NULL, min_reader INTEGER NOT NULL)`

// ErrTooNew means a newer, incompatible F12 has already upgraded this database.
var ErrTooNew = errors.New("this database was upgraded by a newer F12")

func (s *Store) migrate(ctx context.Context, dir string, all []migration) error {
	if _, err := s.db.ExecContext(ctx, schemaInfo); err != nil {
		return err
	}
	latest := all[len(all)-1].version
	have, err := s.readable(ctx, latest)
	if err != nil {
		return err
	}
	if have > 0 && have < latest && !s.db.postgres { // backups of PostgreSQL are the business of its owner
		path := filepath.Join(dir, "backups", fmt.Sprintf("schema-%d-%s.db", have, time.Now().UTC().Format("20060102T150405Z")))
		if err := s.Backup(ctx, path); err != nil {
			return fmt.Errorf("backup before migration: %w", err)
		}
		slog.Info("database backed up before migration", "file", path)
	}
	for _, m := range all {
		if m.version <= have {
			continue
		}
		if err := s.apply(ctx, m); err != nil {
			return fmt.Errorf("migration %d: %w", m.version, err)
		}
	}
	return nil
}

// readable returns the version of the schema, or 0 without one, if a version of F12 that knows
// schemas up to latest can work with it.
func (s *Store) readable(ctx context.Context, latest int) (have int, err error) {
	var minReader int
	err = s.db.QueryRowContext(ctx, `SELECT version, min_reader FROM schema_info`).Scan(&have, &minReader)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if minReader > latest {
		return 0, fmt.Errorf("%w (schema %d, this version reads up to %d); run that version, or restore a backup", ErrTooNew, have, latest)
	}
	return have, nil
}

func (s *Store) apply(ctx context.Context, m migration) error {
	return s.tx(ctx, func(tx *txn) error { return m.apply(ctx, tx) })
}

func (m migration) apply(ctx context.Context, tx *txn) error {
	text := m.sql
	if tx.postgres {
		text = m.postgres
	}
	if _, err := tx.ExecContext(ctx, text); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO schema_info (one, version, min_reader) VALUES (1, ?, ?)
			ON CONFLICT (one) DO UPDATE SET version = excluded.version, min_reader = excluded.min_reader`, m.version, m.minReader)
	return err
}

// Backup writes a consistent copy of the live database. Copying the file itself would miss the
// write-ahead log. The copy holds the encrypted secrets, so it is only readable by F12's user.
func (s *Store) Backup(ctx context.Context, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o600) // VACUUM INTO accepts an empty file and keeps its mode
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `VACUUM INTO ?`, path)
	return err
}
