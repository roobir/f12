// Package pgtest gives tests a place on a PostgreSQL server, if F12_TEST_POSTGRES holds the URL of
// one. The password is in F12_TEST_POSTGRES_PASSWORD.
package pgtest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Wanted reports whether tests should use PostgreSQL.
func Wanted() bool { return os.Getenv("F12_TEST_POSTGRES") != "" }

// Need skips a test that is about PostgreSQL where there is none.
func Need(t testing.TB) {
	t.Helper()
	if !Wanted() {
		t.Skip("F12_TEST_POSTGRES is not set")
	}
}

// Password returns the password for the server.
func Password() (string, error) { return os.Getenv("F12_TEST_POSTGRES_PASSWORD"), nil }

// URL gives every name a schema of its own, which is much faster to create than a database.
func URL(t testing.TB, name string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(name))
	schema := "t" + hex.EncodeToString(sum[:8])
	u, err := url.Parse(os.Getenv("F12_TEST_POSTGRES"))
	if err != nil {
		t.Fatal(err)
	}
	server := u.String()
	Exec(t, server, `CREATE SCHEMA IF NOT EXISTS `+schema)
	t.Cleanup(func() { Exec(t, server, `DROP SCHEMA IF EXISTS `+schema+` CASCADE`) })
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}

// Exec runs a statement on the server.
func Exec(t testing.TB, server, statement string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c, err := pgx.ParseConfig(server)
	if err != nil {
		t.Fatal(err)
	}
	c.Password, _ = Password()
	db, err := pgx.ConnectConfig(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx) //nolint:errcheck // a test is over
	if _, err := db.Exec(ctx, statement); err != nil {
		t.Error(err)
	}
}
