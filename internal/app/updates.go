package app

// Installing versions of F12 on a host without administration.

import (
	"context"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/agent"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/update"
)

const launcherWithin = 3 * time.Second

// binDir is where the launcher looks for installed versions.
func (c Config) binDir() string { return filepath.Join(c.DataDir, "bin") }

// updates returns nil where only a new container image brings a new version.
func (c Config) updates(ctx context.Context) (*agent.Updates, error) {
	client := c.launcher()
	if client == nil {
		return nil, nil //nolint:nilnil // nil is documented
	}
	ctx, cancel := context.WithTimeout(ctx, launcherWithin)
	defer cancel()
	if st, err := client.Status(ctx); err != nil {
		slog.Warn("this host takes no versions from its control host", "err", err)
		return nil, nil //nolint:nilnil // traffic matters more
	} else if st.UpdatesOff != "" {
		return nil, nil //nolint:nilnil // the same
	}
	keys, err := release.TrustedKeys()
	if err != nil {
		return nil, err
	}
	install, err := c.installation()
	if err != nil {
		return nil, err
	}
	return &agent.Updates{Platform: install.Platform,
		Install: func(ctx context.Context, version string, get update.Source) error {
			if err := update.Take(ctx, c.binDir(), keys, install, version, get); err != nil {
				return err
			}
			return client.Activate(ctx, version)
		},
		Undone: func(ctx context.Context) string {
			ctx, cancel := context.WithTimeout(ctx, launcherWithin)
			defer cancel()
			if st, err := client.Status(ctx); err == nil && st.Alert != nil {
				return st.Alert.Reason
			}
			return ""
		}}, nil
}
