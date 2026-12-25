package store

import (
	"errors"
	"testing"

	"github.com/roobir/f12/internal/store/pgtest"
)

func TestMoveWithoutAnAnswer(t *testing.T) {
	pgtest.Need(t)
	dir, place := filled(t), t.TempDir()
	target := Postgres{URL: pgtest.URL(t, place), Password: pgtest.Password}
	breakOff := func(table string) {
		if table == "" { // the note is there, and the move is about to become final
			pgtest.Exec(t, target.URL, `SELECT pg_terminate_backend(pid) FROM pg_locks WHERE relation = 'fence'::regclass AND pid <> pg_backend_pid()`)
		}
	}
	if _, err := MoveTo(t.Context(), dir, target, box(t, 'a'), "one", "0.1.0", Move{copied: breakOff}); err == nil || errors.Is(err, ErrUnsure) {
		t.Errorf("a lost connection: %v", err)
	}
	if err := CheckMoved(dir); err != nil {
		t.Errorf("nothing was moved, but: %v", err)
	}
	if _, err := MoveTo(t.Context(), dir, target, box(t, 'a'), "one", "0.1.0", Move{}); err != nil {
		t.Fatalf("a second attempt: %v", err)
	}
	lost := errors.New("connection lost")
	if err := settle(t.Context(), dir, target, box(t, 'a'), lost); err != nil || CheckMoved(dir) == nil {
		t.Errorf("only the answer was lost: %v", err)
	}
	away := Postgres{URL: "postgres://f12@127.0.0.1:1/f12?sslmode=disable"}
	if err := settle(t.Context(), dir, away, box(t, 'a'), lost); !errors.Is(err, ErrUnsure) || CheckMoved(dir) == nil {
		t.Errorf("no way to find out: %v", err)
	}
}
