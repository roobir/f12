package store

// Connecting to PostgreSQL.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/roobir/f12/internal/secrets"
)

// Postgres says where the database is.
type Postgres struct {
	URL      string                 // without a password
	Password func() (string, error) // asked for every connection, so it can change meanwhile
}

const (
	settingsConns = 10
	eventsConns   = 4 // an attack must not take the connections of the settings
	oldestServer  = 14
)

// check refuses what would work, but not safely.
func (p Postgres) check() (*pgx.ConnConfig, error) {
	u, err := url.Parse(p.URL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return nil, errors.New("F12_DATABASE_URL must look like postgres://user@host/database") // err would repeat the URL
	}
	q := u.Query()
	if _, set := u.User.Password(); set || q.Has("password") {
		return nil, errors.New("F12_DATABASE_URL contains a password; use F12_DATABASE_PASSWORD_FILE instead")
	}
	if !q.Has("sslmode") {
		q.Set("sslmode", "verify-full")
		u.RawQuery = q.Encode()
	}
	c, err := pgx.ParseConfig(u.String())
	if err != nil {
		return nil, errors.New("F12_DATABASE_URL: " + strings.TrimPrefix(err.Error(), "cannot parse `"+u.String()+"`: "))
	}
	if c.Database == "" || c.User == "" {
		return nil, errors.New("F12_DATABASE_URL must name a user and a database")
	}
	c.ConnectTimeout = 5 * time.Second
	c.RuntimeParams["application_name"] = "f12"
	return c, nil
}

// pool connects when it is first used.
func (p Postgres) pool(limit int) (*sql.DB, error) {
	c, err := p.check()
	if err != nil {
		return nil, err
	}
	db := stdlib.OpenDB(*c, stdlib.OptionBeforeConnect(func(_ context.Context, c *pgx.ConnConfig) (err error) {
		if p.Password != nil {
			c.Password, err = p.Password()
		}
		return err
	}))
	db.SetMaxOpenConns(limit)
	db.SetMaxIdleConns(limit)
	db.SetConnMaxIdleTime(5 * time.Minute)
	return db, nil
}

func (p Postgres) store(box *secrets.Box, term int64) (*Store, error) {
	settings, err := p.pool(settingsConns)
	if err != nil {
		return nil, err
	}
	events, err := p.pool(eventsConns)
	if err != nil {
		return nil, errors.Join(err, settings.Close())
	}
	shared := &database{DB: events, postgres: true, term: term, events: true}
	return &Store{db: &database{DB: settings, postgres: true, term: term}, events: shared, figures: shared, box: box}, nil
}

// OpenBeside opens the database beside the active control host, for the command line.
func OpenBeside(ctx context.Context, p Postgres, box *secrets.Box) (*Store, error) {
	s, err := p.store(box, 0)
	if err != nil {
		return nil, err
	}
	if err := s.checkBeside(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("open database: %w", err), s.Close())
	}
	return s, nil
}

func (s *Store) checkBeside(ctx context.Context) error {
	var there bool
	if err := s.db.QueryRowContext(ctx, `SELECT to_regclass('schema_info') IS NOT NULL`).Scan(&there); err != nil {
		return err
	}
	have := 0
	if there {
		var err error
		if have, err = s.readable(ctx, SchemaVersion()); err != nil {
			return err
		}
	}
	if have < SchemaVersion() {
		return errors.New("this version of F12 has not run on this database yet; start it first")
	}
	return s.checkKey(ctx)
}

// checkServer looks at the server once per turn.
func checkServer(ctx context.Context, db *sql.DB) error {
	var number int
	var encoding string
	var encrypted bool
	err := db.QueryRowContext(ctx, `SELECT current_setting('server_version_num')::int, current_setting('server_encoding'),
		COALESCE((SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()), FALSE) OR inet_client_addr() IS NULL`).Scan(&number, &encoding, &encrypted)
	switch {
	case err != nil:
		return err
	case number/10000 < oldestServer:
		return fmt.Errorf("PostgreSQL %d is too old; F12 needs version %d or newer", number/10000, oldestServer)
	case encoding != "UTF8":
		return fmt.Errorf("the database uses the encoding %s; create it with UTF8", encoding)
	case !encrypted:
		slog.Warn("the connection to PostgreSQL is not encrypted; leave sslmode out of F12_DATABASE_URL unless the network is private")
	}
	return nil
}
