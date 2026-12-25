package store

// One way to talk to SQLite and PostgreSQL. Queries are written once, in the SQL that both
// understand, with ? for parameters.

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
)

// database is a pool of connections. Its methods hide those of sql.DB.
type database struct {
	*sql.DB
	postgres bool
	term     int64 // see lease.go; 0 for SQLite and for the command line
	events   bool  // does not wait for changes to the settings, nor they for it
}

// txn is a transaction. Its methods hide those of sql.Tx.
type txn struct {
	*sql.Tx
	postgres bool
}

// ErrNotActive means that another control host has taken over, or may do so at any moment.
var ErrNotActive = errors.New("this is not the active control host any more")

// QueryContext runs a query that changes nothing.
func (d *database) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	q, args = translate(d.postgres, q, args)
	return d.DB.QueryContext(ctx, q, args...)
}

// QueryRowContext runs a query that changes nothing.
func (d *database) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	q, args = translate(d.postgres, q, args)
	return d.DB.QueryRowContext(ctx, q, args...)
}

// ExecContext makes one change, with the same guarantees as inTx.
func (d *database) ExecContext(ctx context.Context, q string, args ...any) (res sql.Result, err error) {
	if !d.postgres {
		return d.DB.ExecContext(ctx, q, args...)
	}
	err = inTx(ctx, d, func(tx *txn) error {
		res, err = tx.ExecContext(ctx, q, args...)
		return err
	})
	return res, err
}

func (t *txn) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	q, args = translate(t.postgres, q, args)
	return t.Tx.QueryContext(ctx, q, args...)
}

func (t *txn) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	q, args = translate(t.postgres, q, args)
	return t.Tx.QueryRowContext(ctx, q, args...)
}

func (t *txn) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	q, args = translate(t.postgres, q, args)
	return t.Tx.ExecContext(ctx, q, args...)
}

// translate numbers the parameters for PostgreSQL.
func translate(postgres bool, q string, args []any) (string, []any) {
	if !postgres {
		return q, args
	}
	var b strings.Builder
	n := 0
	for part := range strings.SplitSeq(q, "?") {
		if n > 0 {
			b.WriteString("$" + strconv.Itoa(n))
		}
		b.WriteString(part)
		n++
	}
	out := make([]any, len(args))
	for i, a := range args {
		if s, ok := a.(string); ok {
			a = clean(s)
		}
		out[i] = a
	}
	return b.String(), out
}

// clean removes what the text type of PostgreSQL cannot hold.
func clean(s string) string { return strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), "\uFFFD") }

// inTx runs fn in a transaction. Transactions that change settings run one after the other, so
// what fn has checked stays true. SQLite does that by itself.
func inTx(ctx context.Context, d *database, fn func(*txn) error) error {
	raw, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer raw.Rollback() //nolint:errcheck // a no-op after Commit
	tx := &txn{raw, d.postgres}
	if d.postgres {
		if err := d.enter(ctx, tx); err != nil {
			return err
		}
	}
	if err := fn(tx); err != nil {
		return err
	}
	return raw.Commit()
}
