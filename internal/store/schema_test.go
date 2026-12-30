package store

// The schemas for SQLite and PostgreSQL are written by hand, so nothing else notices a column that
// one of them lacks.

import (
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/store/pgtest"
)

func TestSchemasMatch(t *testing.T) {
	pgtest.Need(t)
	lite, err := Open(t.Context(), t.TempDir(), box(t, 'a'))
	if err != nil {
		t.Fatal(err)
	}
	defer lite.Close()
	const columns = `SELECT m.name || '.' || c.name FROM sqlite_master m, pragma_table_info(m.name) c WHERE m.type = 'table'`
	want := slices.Concat(names(t, lite.db, columns), names(t, lite.events, columns), names(t, lite.figures, columns), []string{
		"attacks.request", "rulepacks.rowid", // see the schema
		"lease.one", "lease.term", "lease.holder", "lease.ends_at", "fence.one", "fence.term",
		"control_hosts.id", "control_hosts.name", "control_hosts.version", "control_hosts.seen_at",
	})
	got := names(t, open(t, t.TempDir()).db, `SELECT table_name || '.' || column_name FROM information_schema.columns WHERE table_schema = current_schema()`)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		t.Errorf("SQLite and what is special: %s\nPostgreSQL: %s", strings.Join(want, " "), strings.Join(got, " "))
	}
	for _, m := range migrations() {
		if m.version >= 5 && m.postgres == "" {
			t.Errorf("schema %d has no version for PostgreSQL", m.version)
		}
	}
}

func names(t *testing.T, d *database, q string) (out []string) {
	t.Helper()
	rows, err := d.QueryContext(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
