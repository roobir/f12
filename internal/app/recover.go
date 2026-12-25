package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

// openExisting opens the database beside a running F12.
func (c Config) openExisting(ctx context.Context) (*store.Store, error) {
	if err := c.checkDatabase(); err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(c.DataDir, store.File)); err != nil && c.Database.URL == "" {
		return nil, fmt.Errorf("there is no F12 database in %s: %w", c.DataDir, err) // opening would create one
	}
	box, err := c.Key.Box()
	if err != nil {
		return nil, err
	}
	if c.Database.URL != "" {
		return store.OpenBeside(ctx, c.Database, box)
	}
	if err := store.CheckMoved(c.DataDir); err != nil {
		return nil, err
	}
	return store.Open(ctx, c.DataDir, box)
}

// ResetPassword is the way back in when nobody can sign in any more. It runs next to a working
// F12; whoever can start programs in the container controls its data anyway.
func ResetPassword(ctx context.Context, c Config, name string, out io.Writer) (err error) {
	st, err := c.openExisting(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, st.Close()) }()
	u, err := st.UserByName(ctx, strings.ToLower(strings.TrimSpace(name)))
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("there is no user %q", name)
	} else if err != nil {
		return err
	}
	if u.SecondFactor { // the app may be what was lost
		if err := st.DisableSecondFactor(ctx, u.ID, ""); err != nil {
			return err
		}
		if err := st.Audit(ctx, "command line", "container", "turned off one-time codes of", u.Name); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "One-time codes for %s are off now. Turn them on again on the System page.\n", u.Name); err != nil {
			return err
		}
	}
	password, hash, until := auth.Temporary()
	if err := st.SetPassword(ctx, u.ID, hash, until); err != nil {
		return err
	}
	if err := st.Audit(ctx, "command line", "container", "reset password", u.Name); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Temporary password for %s, valid until %s:\n%s\n", u.Name, time.Unix(until, 0).Format(time.DateTime), password)
	return err
}
