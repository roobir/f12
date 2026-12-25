package agent

// The copy of the last good settings on disk. With it, this host can restart and serve its sites while the
// control host is away. It holds private keys, so it is encrypted; the key can come from outside this machine.

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
)

// settings are one configuration. Its endpoints are worked out here, because names of backends
// are looked up from this host.
type settings struct {
	version string
	body    []byte // as the control host sent them
	out     *compile.Output
	pools   []model.Pool
}

// SettingsFile is the copy, in the data directory.
const SettingsFile = "settings.sealed"

// Copy keeps settings on disk. Without a key it keeps nothing.
type Copy struct {
	path string
	box  *secrets.Box
}

// NewCopy keeps the settings in dir. A nil box switches this off and removes what is there.
func NewCopy(dir string, box *secrets.Box) *Copy {
	c := &Copy{filepath.Join(dir, SettingsFile), box}
	if box == nil {
		c.drop()
	}
	return c
}

type copied struct {
	Version  string `json:"version"`
	Settings []byte `json:"settings"`
}

// save only logs a failure: this host serves its sites all the same.
func (c *Copy) save(s *settings) {
	if c == nil || c.box == nil || s == nil {
		return
	}
	raw, err := json.Marshal(copied{s.version, s.body})
	if err == nil {
		raw, err = c.box.Seal(SettingsFile, raw)
	}
	if err == nil {
		err = replace(c.path, raw)
	}
	if err != nil {
		slog.Warn("the copy of the settings was not saved; this host needs the control host for its next start", "err", err)
	}
}

func (c *Copy) load() (*copied, error) {
	raw, err := os.ReadFile(c.path)
	if err != nil {
		return nil, err
	}
	if raw, err = c.box.Open(SettingsFile, raw); err != nil {
		return nil, err
	}
	var out copied
	return &out, json.Unmarshal(raw, &out)
}

// drop is for a host that was removed: it must not come back with its old sites after a restart.
func (c *Copy) drop() {
	if c == nil {
		return
	}
	if err := os.Remove(c.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("the copy of the settings cannot be removed", "file", c.path, "err", err)
	}
}

// restore serves the sites from the copy until the control host answers. Its rules are on disk as well.
func (a *Agent) restore(ctx context.Context) {
	if a.id == nil || a.opt.Copy == nil || a.opt.Copy.box == nil {
		return
	}
	last, err := a.opt.Copy.load()
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err == nil {
		err = a.proxy.apply(ctx, last.Version, last.Settings, func(context.Context, string) ([]byte, error) {
			return nil, errors.New("they are not on this host")
		})
	}
	if err != nil {
		slog.Warn("the copy of the settings cannot be used; waiting for the control host", "err", err)
		return
	}
	slog.Info("started with the copy of the last settings; asking the control host for newer ones")
}

// replace writes a file in one step, so a crash leaves either the old or the new one.
func replace(path string, raw []byte) error {
	f, err := os.OpenFile(path+".new", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
