package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
)

// published is one entry of the release list.
type published struct {
	version release.Version
	assets  map[string]string // file name to address
}

// list returns stable releases, newest first. Entries with other tags are not F12 versions.
func (u *Updater) list(ctx context.Context, maxAge time.Duration) ([]published, error) {
	entries, err := u.feed.Releases(ctx, maxAge)
	if err != nil {
		return nil, err
	}
	var out []published
	for _, e := range entries {
		v, err := release.ParseVersion(strings.TrimPrefix(e.Tag, "v"))
		if err != nil || v.Prerelease() {
			continue
		}
		out = append(out, published{version: v, assets: e.Assets})
	}
	slices.SortFunc(out, func(a, b published) int { return b.version.Compare(a.version) })
	return out, nil
}

// Install downloads a version that Check has offered and asks the launcher to switch to it. Before that it
// calls prepare, which can still prevent it.
func (u *Updater) Install(ctx context.Context, version string, prepare func(context.Context) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.launcher == nil {
		return errors.New("F12 was started without its launcher")
	}
	status, err := u.launcher.Status(ctx)
	if err != nil {
		return err
	}
	if status.UpdatesOff != "" {
		return errors.New(status.UpdatesOff)
	}
	offer, err := u.check(ctx, feed.Hourly)
	if err != nil {
		return err
	}
	if offer.candidate == nil || offer.Install != version {
		return fmt.Errorf("F12 %s is not on offer; check for updates again", version)
	}
	if err := u.download(ctx, offer.candidate); err != nil {
		return fmt.Errorf("download F12 %s: %w", version, err)
	}
	if err := prepare(ctx); err != nil {
		return err
	}
	return u.launcher.Activate(ctx, version)
}

// download stores the binary next to its manifest. Nothing runs until the launcher has verified
// the files again, so an interrupted download is harmless.
func (u *Updater) download(ctx context.Context, c *candidate) error {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	body, err := u.feed.Open(ctx, c.assets[c.artifact.File])
	if err != nil {
		return err
	}
	defer body.Close()
	return save(u.binDir, c, body)
}

// save checks a binary while it writes it.
func save(binDir string, c *candidate, body io.Reader) error {
	path := filepath.Join(binDir, launcher.FileName(c.manifest.Version))
	h := sha256.New()
	limited := io.LimitReader(body, c.artifact.Size+1) // one more byte reveals a file that is too long
	if err := writeFile(path, 0o500, io.TeeReader(limited, h)); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != c.artifact.SHA256 {
		return errors.Join(errors.New("the file does not match its signed checksum"), os.Remove(path))
	}
	return errors.Join(
		writeFile(path+"."+release.ManifestName, 0o400, strings.NewReader(string(c.raw))),
		writeFile(path+"."+release.SignatureName, 0o400, strings.NewReader(string(c.signature))))
}

// writeFile writes to a temporary name first, so a partial file never carries the real one.
func writeFile(path string, mode os.FileMode, from io.Reader) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // a no-op after the rename
	_, err = io.Copy(f, from)
	if err = errors.Join(err, f.Chmod(mode), f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
