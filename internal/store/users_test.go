package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func addUser(t *testing.T, s *Store, id, role string) {
	t.Helper()
	if err := s.CreateUser(t.Context(), User{ID: id, Name: id, Role: role, View: "quick"}); err != nil {
		t.Fatal(err)
	}
}

func TestTheLastAdministratorStays(t *testing.T) {
	s := open(t, t.TempDir())
	addUser(t, s, "anna", RoleAdmin)
	addUser(t, s, "ben", "reader")
	if err := s.DeleteUser(t.Context(), "anna"); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("deleting the last administrator: %v", err)
	}
	if err := s.SetRole(t.Context(), "anna", "operator"); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("demoting the last administrator: %v", err)
	}
	if err := s.DeleteUser(t.Context(), "nobody"); err == nil {
		t.Error("deleting an unknown user succeeded")
	}
	if err := s.CreateUser(t.Context(), User{ID: "x", Name: "ben"}); !errors.Is(err, ErrConflict) {
		t.Errorf("a second ben: %v", err)
	}
}

func TestAdministratorsCannotRemoveEachOtherAtOnce(t *testing.T) {
	s := open(t, t.TempDir())
	for range 20 {
		addUser(t, s, "anna", RoleAdmin)
		addUser(t, s, "ben", RoleAdmin)
		var wg sync.WaitGroup
		results := make([]error, 2)
		for i, id := range []string{"anna", "ben"} {
			wg.Go(func() { results[i] = s.DeleteUser(t.Context(), id) })
		}
		wg.Wait()
		if (results[0] == nil) == (results[1] == nil) {
			t.Fatalf("exactly one deletion should succeed: %v", results)
		}
		if _, err := s.db.ExecContext(t.Context(), `DELETE FROM users`); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeletingAUserEndsTheirSessions(t *testing.T) {
	s := open(t, t.TempDir())
	addUser(t, s, "anna", RoleAdmin)
	addUser(t, s, "ben", RoleAdmin)
	if err := s.AddSession(t.Context(), "hash", "ben", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if u, err := s.SessionUser(t.Context(), "hash"); err != nil || u.LastSignIn == 0 {
		t.Fatalf("signed in: %+v %v", u, err)
	}
	if err := s.EnableSecondFactor(t.Context(), "ben", SecondFactor{Secret: []byte("x"), Recovery: []string{"r"}}, "hash"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(t.Context(), "ben"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CodeSecret(t.Context(), "ben"); !errors.Is(err, ErrNotFound) {
		t.Errorf("the code secret survived: %v", err)
	}
	if _, err := s.SessionUser(t.Context(), "hash"); !errors.Is(err, ErrNotFound) {
		t.Errorf("the session survived: %v", err)
	}
}

func TestUsersOfTheFirstSchemaKeepWorking(t *testing.T) {
	onlySQLite(t)
	dir := t.TempDir()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, File)+pragmas)
	if err != nil {
		t.Fatal(err)
	}
	old := &Store{db: &database{DB: db}, events: &database{DB: db}, figures: &database{DB: db}, box: box(t, 'a')}
	if err := old.migrate(t.Context(), dir, migrations()[:1]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users (id, name, password, role, created_at) VALUES ('a', 'anna', 'hash', 'admin', 5)`); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	u, err := open(t, dir).UserByName(t.Context(), "anna")
	if err != nil || u.Role != RoleAdmin || u.TemporaryUntil != 0 || u.CreatedAt != 5 {
		t.Errorf("after the upgrade: %+v %v", u, err)
	}
}
