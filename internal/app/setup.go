package app

// The first start, before there is an administrator.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/api"
	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

// setupCodeFile holds the code for the command "f12 setup-code"; it is empty once F12 is set up. It is in
// the directory of the running F12, which only F12 itself and root can read.
const setupCodeFile = "setup-code"

// firstRunToken prints a one-time code until the first administrator exists.
func (c Config) firstRunToken(ctx context.Context, st *store.Store) (*api.Setup, error) {
	done, err := st.HasUsers(ctx)
	if err != nil {
		return nil, err
	}
	keep := func(code string) {
		if err := os.WriteFile(filepath.Join(c.RunDir, setupCodeFile), []byte(code), 0o600); err != nil {
			slog.Warn(`the command "f12 setup-code" will not work`, "err", err)
		}
	}
	setup := &api.Setup{Token: auth.Token(), Done: func() { keep("") }}
	if done {
		keep("")
		return setup, nil
	}
	keep(setup.Token)
	// Installers look for "code=" in this line, so no other line of the log may have it.
	slog.Warn("F12 is not set up yet: open the administration page and enter this code", "code", setup.Token)
	// Once more on a line of its own: journalctl cuts long lines at the edge of the screen.
	fmt.Fprintf(os.Stderr, "\n  Setup code: %s\n\n", setup.Token)
	return setup, nil
}

// SetupCode prints the code of the F12 that runs now. Right after a start it waits a moment for it.
func SetupCode(ctx context.Context, c Config, out io.Writer) error {
	path := filepath.Join(c.RunDir, setupCodeFile)
	for ctx.Err() == nil {
		code, err := os.ReadFile(path)
		switch {
		case err == nil && len(bytes.TrimSpace(code)) == 0:
			return errors.New("F12 is already set up; sign in instead. Locked out? See f12 reset-password")
		case err == nil:
			_, err = fmt.Fprintln(out, string(code))
			return err
		case !errors.Is(err, os.ErrNotExist):
			return err
		}
		select {
		case <-ctx.Done():
		case <-time.After(500 * time.Millisecond):
		}
	}
	return errors.New("there is no setup code yet; is F12 running? A host that only carries traffic needs none")
}
