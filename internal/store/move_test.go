package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store/pgtest"
)

func TestMove(t *testing.T) {
	pgtest.Need(t)
	dir, target := filled(t), Postgres{URL: pgtest.URL(t, t.TempDir()), Password: pgtest.Password}
	move := func(m Move) ([]Moved, error) { return MoveTo(t.Context(), dir, target, box(t, 'a'), "one", "0.1.0", m) }
	checked, err := move(Move{Check: true, Events: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range checked {
		if x.Rows == 0 {
			t.Errorf("this test has nothing in %s", x.Table)
		}
	}
	if _, err := OpenBeside(t.Context(), target, box(t, 'a')); err == nil || !strings.Contains(err.Error(), "start it first") {
		t.Errorf("a check left something behind: %v", err)
	}
	moved, err := move(Move{Events: true})
	if err != nil || !reflect.DeepEqual(moved, checked) {
		t.Fatalf("%+v instead of %+v: %v", moved, checked, err)
	}
	if _, err := move(Move{}); err == nil || !strings.Contains(err.Error(), "moved to") {
		t.Errorf("a second move: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, movedFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := move(Move{}); err == nil || !strings.Contains(err.Error(), "use an empty one") {
		t.Errorf("a move onto an installation: %v", err)
	}
	sameContent(t, dir, target)
}

// sameContent compares what F12 reads from both, and that new rows get new numbers.
func sameContent(t *testing.T, dir string, target Postgres) {
	t.Helper()
	old, err := Open(t.Context(), dir, box(t, 'a'))
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	c, err := Join(target, box(t, 'a'), "two", "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	now := lead(t, c)
	for what, read := range map[string]func(*Store) (any, error){
		"objects":      func(s *Store) (any, error) { return s.Objects(t.Context()) },
		"snapshot":     func(s *Store) (any, error) { return s.Snapshot(t.Context(), 0) },
		"users":        func(s *Store) (any, error) { return s.Users(t.Context()) },
		"certificates": func(s *Store) (any, error) { return s.Certificates(t.Context()) },
		"key":          func(s *Store) (any, error) { return s.Secret(t.Context(), KeySecret("c")) },
		"code":         func(s *Store) (any, error) { return s.CodeSecret(t.Context(), "anna") },
		"hosts":        func(s *Store) (any, error) { return s.Hosts(t.Context()) },
		"join codes":   func(s *Store) (any, error) { return s.JoinCodes(t.Context()) },
		"packs":        func(s *Store) (any, error) { return s.Rulepacks(t.Context()) },
		"archive":      func(s *Store) (any, error) { return s.RulepackArchive(t.Context(), "1") },
		"rules":        func(s *Store) (any, error) { return s.RuleState(t.Context()) },
		"attacks":      func(s *Store) (any, error) { return s.Attacks(t.Context(), AttackFilter{Limit: 10}) },
		"figures":      func(s *Store) (any, error) { return s.AllFigures(t.Context(), 60, 0, 1000) },
		"events":       func(s *Store) (any, error) { return s.Incidents(t.Context(), 0, 10) },
		"standby":      func(s *Store) (any, error) { return s.Standby(t.Context()) },
		"trials":       func(s *Store) (any, error) { return s.CountTrial(t.Context(), "2") },
	} {
		a, err1 := read(old)
		b, err2 := read(now)
		if err := errors.Join(err1, err2); err != nil || !reflect.DeepEqual(a, b) {
			t.Errorf("%s: %+v became %+v, %v", what, a, b, err)
		}
	}
	snap, err := now.Commit(t.Context(), &model.Config{}, "anna", "after")
	if err != nil || snap.Seq != 4 {
		t.Errorf("the next version: %+v %v", snap, err)
	}
	if err := now.Audit(t.Context(), "anna", "", "after", ""); err != nil {
		t.Error(err)
	}
	if id, err := now.StartIncident(t.Context(), Incident{Code: "CPU_HIGH", Severity: "warning"}); err != nil || id != 3 {
		t.Errorf("the next event has number %d: %v", id, err)
	}
	if _, err := now.SessionUser(t.Context(), "session"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a session moved: %v", err)
	}
}

func TestMoveThatFails(t *testing.T) {
	pgtest.Need(t)
	dir, place := filled(t), t.TempDir()
	target := Postgres{URL: pgtest.URL(t, place), Password: pgtest.Password}
	if _, err := MoveTo(t.Context(), dir, target, box(t, 'b'), "one", "0.1.0", Move{}); err == nil {
		t.Error("moved with another key")
	}
	ctx, cancel := context.WithCancel(t.Context())
	stopAfter := func(table string) {
		if table == "users" {
			cancel()
		}
	}
	if _, err := MoveTo(ctx, dir, target, box(t, 'a'), "one", "0.1.0", Move{copied: stopAfter}); !errors.Is(err, context.Canceled) {
		t.Errorf("an interruption: %v", err)
	}
	if _, err := OpenBeside(t.Context(), target, box(t, 'a')); err == nil || !strings.Contains(err.Error(), "start it first") {
		t.Errorf("an interruption left something behind: %v", err)
	}
	if err := CheckMoved(dir); err != nil {
		t.Errorf("after an interruption: %v", err)
	}
	if _, err := MoveTo(t.Context(), dir, target, box(t, 'a'), "one", "0.1.0", Move{}); err != nil {
		t.Errorf("again after an interruption: %v", err)
	}
	busy := t.TempDir()
	open(t, busy)
	if _, err := MoveTo(t.Context(), filled(t), Postgres{URL: pgtest.URL(t, busy), Password: pgtest.Password}, box(t, 'a'), "two", "0.1.0", Move{}); err == nil || !strings.Contains(err.Error(), "is using this database") {
		t.Errorf("a database in use: %v", err)
	}
}
