package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store/pgtest"
)

func box(t *testing.T, fill byte) *secrets.Box {
	t.Helper()
	b, err := secrets.New([]byte(strings.Repeat(string(fill), 32)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// open opens the database that belongs to dir; see package pgtest for which kind.
func open(t *testing.T, dir string) *Store {
	t.Helper()
	if pgtest.Wanted() {
		return lead(t, member(t, dir, "one"))
	}
	s, err := Open(t.Context(), dir, box(t, 'a'))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func onlySQLite(t *testing.T) {
	t.Helper()
	if pgtest.Wanted() {
		t.Skip("about files of SQLite")
	}
}

func object(kind, id string, version int, v any) Object {
	body, _ := json.Marshal(v)
	return Object{Kind: kind, ID: id, Version: version, Body: body}
}

var web = model.Pool{ID: "p", Name: "web", Algorithm: "round_robin", Members: []model.Member{{Address: "192.0.2.1", Port: 80, Weight: 1, State: model.MemberEnabled}}}

func TestWrongKeyIsRefused(t *testing.T) {
	onlySQLite(t)
	dir := t.TempDir()
	open(t, dir).Close()
	if _, err := Open(t.Context(), dir, box(t, 'b')); err == nil || !strings.Contains(err.Error(), "encryption key") {
		t.Fatalf("a foreign key was accepted: %v", err)
	}
}

func TestStaleEditIsAConflict(t *testing.T) {
	s := open(t, t.TempDir())
	if err := s.Put(t.Context(), object("pools", "p", 0, web)); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(t.Context(), object("pools", "p", 1, web)); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(t.Context(), object("pools", "p", 1, web)); !errors.Is(err, ErrConflict) {
		t.Fatalf("second edit of version 1: %v", err)
	}
}

func TestInvalidChangeLeavesTheDraftAlone(t *testing.T) {
	s := open(t, t.TempDir())
	site := model.Site{ID: "s", Name: "s", Enabled: true, Kind: model.KindHTTP, Hostnames: []string{"a.test"}, PoolID: "p"}
	if err := s.PutAll(t.Context(), []Object{object("pools", "p", 0, web), object("sites", "s", 0, site)}); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(t.Context(), "pools", "p", 1); err == nil {
		t.Fatal("a pool in use was deleted")
	}
	if c, err := s.Draft(t.Context()); err != nil || len(c.Pools) != 1 {
		t.Fatalf("draft after a refused delete: %+v %v", c, err)
	}
}

func TestUnknownFields(t *testing.T) {
	s := open(t, t.TempDir())
	body := json.RawMessage(`{"id":"p","name":"web","algorithm":"round_robin","members":[],"fromTheFuture":1}`)
	if err := s.Put(t.Context(), Object{Kind: "pools", ID: "p", Body: body}); err == nil {
		t.Error("a misspelled field from a client was accepted")
	}
	// Written by a newer version before its update was rolled back.
	if _, err := s.db.ExecContext(t.Context(), `INSERT INTO objects (kind, id, name, version, body, updated_at) VALUES ('pools', 'p', 'web', 1, ?, 0)`, string(body)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Draft(t.Context()); err != nil {
		t.Errorf("a draft from a newer version is unreadable: %v", err)
	}
}

func TestMigrationBacksUpAndSetsReader(t *testing.T) {
	onlySQLite(t)
	dir := t.TempDir()
	s := open(t, dir)
	next := append(migrations(), migration{version: SchemaVersion() + 1, minReader: 1, sql: `CREATE TABLE extra (id INTEGER)`})
	if err := s.migrate(t.Context(), dir, next); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "backups", "schema-*.db"))
	if len(files) != 1 {
		t.Fatalf("backups: %v", files)
	}
	if info, _ := os.Stat(files[0]); info.Mode().Perm() != 0o600 || info.Size() == 0 {
		t.Errorf("backup mode %v, size %d", info.Mode(), info.Size())
	}
	if err := s.migrate(t.Context(), dir, migrations()); err != nil {
		t.Errorf("the previous version cannot run on an additive schema: %v", err)
	}
	breaking := append(slices.Clone(next), migration{version: SchemaVersion() + 2, minReader: SchemaVersion() + 2, sql: `DROP TABLE extra`})
	if err := s.migrate(t.Context(), dir, breaking); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(t.Context(), dir, migrations()); !errors.Is(err, ErrTooNew) {
		t.Errorf("an old version opened a breaking schema: %v", err)
	}
}

func TestFailedMigrationChangesNothing(t *testing.T) {
	onlySQLite(t)
	dir := t.TempDir()
	s := open(t, dir)
	bad := append(migrations(), migration{version: SchemaVersion() + 1, minReader: 1, sql: `CREATE TABLE extra (id INTEGER); NOT SQL`})
	if err := s.migrate(context.Background(), dir, bad); err == nil {
		t.Fatal("a broken migration reported success")
	}
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = 'extra'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("half a migration stayed: %d %v", n, err)
	}
}
