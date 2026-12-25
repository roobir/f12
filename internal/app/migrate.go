package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
)

// MigrateDatabase runs "f12 migrate db": from SQLite in the data directory to PostgreSQL.
func MigrateDatabase(ctx context.Context, c Config, args []string, out io.Writer) error {
	var m store.Move
	f := flag.NewFlagSet("", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.BoolVar(&m.Check, "check", false, "")
	f.BoolVar(&m.Events, "events", false, "")
	if f.Parse(args) != nil || f.NArg() > 0 {
		return ErrUsage
	}
	if c.Database.URL == "" {
		return errors.New("set F12_DATABASE_URL to the PostgreSQL database, and F12_DATABASE_PASSWORD_FILE to its password")
	}
	if _, err := os.Stat(filepath.Join(c.DataDir, store.File)); err != nil {
		return fmt.Errorf("there is no F12 database in %s: %w", c.DataDir, err)
	}
	unlock, err := lock(filepath.Join(c.DataDir, "f12.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	box, err := c.Key.Box()
	if err != nil {
		return err
	}
	moved, err := store.MoveTo(ctx, c.DataDir, c.Database, box, c.Name, release.Current, m)
	if errors.Is(err, store.ErrUnsure) {
		return err
	} else if err != nil {
		return fmt.Errorf("nothing was moved: %w", err)
	}
	w := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	for _, t := range moved {
		fmt.Fprintf(w, "%s\t%d\n", t.Table, t.Rows) //nolint:errcheck // Flush returns the error
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if m.Check {
		_, err = fmt.Fprintln(out, "Everything can be moved. This was only a check, and nothing has changed.")
		return err
	}
	_, err = fmt.Fprintf(out, "Moved. Start F12 with the same F12_DATABASE_URL and with F12_MODE=%s now.\n", ModeControl)
	if err == nil && c.Key.Value == "" && c.Key.File == "" {
		_, err = fmt.Fprintf(out, "Every control host needs the encryption key in %s as F12_ENCRYPTION_KEY_FILE. Keep a copy elsewhere.\n", c.Key.Generated)
	}
	return err
}
