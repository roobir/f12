package store

// What an update of F12 itself needs from the database.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	noLook = "updates/no-look"
	// copiesKept limits how many copies from before an update stay.
	copiesKept = 3
	copyPrefix = "before-"
)

// LooksForUpdates reports whether F12 looks for new versions once a day. It does unless somebody turned it off.
func (s *Store) LooksForUpdates(ctx context.Context) (bool, error) {
	_, err := s.Secret(ctx, noLook)
	if errors.Is(err, ErrNotFound) {
		return true, nil
	}
	return false, err
}

// SetLooksForUpdates turns the daily look on or off.
func (s *Store) SetLooksForUpdates(ctx context.Context, on bool) error {
	if on {
		return s.DeleteSecret(ctx, noLook)
	}
	return s.SetSecret(ctx, noLook, []byte("off"))
}

// CopyBefore saves a copy of the database before F12 becomes another version, and says so in the event log.
// It keeps the newest copies.
func (s *Store) CopyBefore(ctx context.Context, version string) error {
	if s.db.postgres {
		return nil // backups of PostgreSQL are the business of its owner
	}
	dir := filepath.Join(s.dir, "backups")
	path := filepath.Join(dir, copyPrefix+version+"-"+time.Now().UTC().Format("20060102T150405Z")+".db")
	if err := s.Backup(ctx, path); err != nil {
		return fmt.Errorf("copy the database before the update: %w", err)
	}
	s.AddNews(ctx, Incident{Code: "F12_UPDATE_BEGAN", Kind: "system", Name: version, Message: "F12 " + version + " is being installed. A copy of the database from before is " + path + "."})
	return pruneCopies(dir)
}

func pruneCopies(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	type file struct {
		name string
		at   time.Time
	}
	var copies []file
	for _, e := range entries {
		if info, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), copyPrefix) {
			copies = append(copies, file{e.Name(), info.ModTime()})
		}
	}
	slices.SortFunc(copies, func(a, b file) int { return b.at.Compare(a.at) })
	for _, old := range copies[min(len(copies), copiesKept):] {
		if err := os.Remove(filepath.Join(dir, old.name)); err != nil {
			return err
		}
	}
	return nil
}
