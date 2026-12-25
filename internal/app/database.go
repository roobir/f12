package app

// Several control hosts on one PostgreSQL database.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync/atomic"

	"github.com/roobir/f12/internal/kube"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

// databasePassword reads the password anew each time, so that a changed file works at once.
func databasePassword() (string, error) {
	value, file := os.Getenv("F12_DATABASE_PASSWORD"), os.Getenv("F12_DATABASE_PASSWORD_FILE")
	switch {
	case value != "" && file != "":
		return "", errors.New("set F12_DATABASE_PASSWORD or F12_DATABASE_PASSWORD_FILE, not both")
	case file == "":
		return value, nil
	}
	raw, err := os.ReadFile(file)
	if errors.Is(err, os.ErrPermission) {
		return "", fmt.Errorf("user ID %d cannot read the database password; change the owner or mode of the file: %w", os.Getuid(), err)
	}
	return strings.TrimRight(string(raw), "\r\n"), err
}

// checkDatabase finds mistakes that would otherwise only show when this host takes over.
func (c Config) checkDatabase() error {
	if c.Database.URL == "" {
		return nil
	}
	if c.Mode != ModeControl {
		return fmt.Errorf("PostgreSQL needs %s=%s, with the proxy in a container or host of its own", ModeVar, ModeControl)
	}
	if c.Key.Value == "" && c.Key.File == "" {
		return errors.New("every control host needs the same encryption key: set F12_ENCRYPTION_KEY_FILE")
	}
	_, err := c.Database.Password()
	return err
}

// takeTurns runs the active part whenever it is this host's turn. A host that waits is as healthy
// as the active one, and a database that is away is no reason to undo an update.
func (c Config) takeTurns(ctx context.Context, box *secrets.Box, status *atomic.Value) error {
	cluster, err := store.Join(c.Database, box, c.Name, release.Current)
	if err != nil {
		return err
	}
	defer func() {
		if err := cluster.Close(); err != nil {
			slog.Error("close the database", "err", err)
		}
	}()
	service, err := kube.FromEnv(map[string]int{"admin": c.AdminPort, "hosts": c.HostsPort})
	if err != nil {
		return err
	}
	status.Store(launcher.StatusReady)
	return cluster.Lead(ctx, func(ctx context.Context, st *store.Store) error {
		if service != nil {
			go service.Lead(ctx)
		}
		defer status.Store(launcher.StatusReady) // it waits again
		return c.active(ctx, st, status)
	})
}
