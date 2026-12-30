package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDamagedFiguresStartAgain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FiguresFile)
	if err := os.WriteFile(path, []byte("this is not a database, but long enough to look like the head of one, which has a hundred bytes or more in it"), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := openFigures(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".damaged"); err != nil {
		t.Error(err)
	}
}

func TestOtherTroubleKeepsTheFigures(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FiguresFile)
	if err := os.Mkdir(path, 0o700); err != nil { // it cannot be opened, but nothing says that it is damaged
		t.Fatal(err)
	}
	if db, err := openFigures(t.Context(), dir); err == nil {
		t.Error("opened a directory", db.Close())
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("it was moved away")
	}
}
