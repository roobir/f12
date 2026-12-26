package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCopiesBeforeUpdates(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	backups := filepath.Join(dir, "backups")
	if s.db.postgres {
		t.Skip("PostgreSQL has backups of its own")
	}
	if err := os.MkdirAll(backups, 0o700); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"schema-1.db", "before-0.0.1.db", "before-0.0.2.db", "before-0.0.3.db"} {
		path, at := filepath.Join(backups, name), time.Now().Add(time.Duration(i-10)*time.Hour)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CopyBefore(t.Context(), "9.9.9"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(backups)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if got := strings.Join(names, " "); len(names) != 4 || strings.Contains(got, "0.0.1") || !strings.Contains(got, "schema-1.db") {
		t.Errorf("copies: %s", got)
	}
	news, err := s.LastNews(t.Context(), "F12_UPDATE_BEGAN")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(news.Message, "from before is ")
	if info, err := os.Stat(strings.TrimSuffix(rest, ".")); err != nil || info.Size() == 0 || info.Mode().Perm() != 0o600 {
		t.Errorf("the copy that the event names: %+v %v", info, err)
	}
}
