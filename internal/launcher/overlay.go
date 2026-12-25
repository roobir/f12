package launcher

// Binaries installed under /data/bin. Nothing found there is trusted because of where it is: the
// manifest signature is checked at every start and the content while it is loaded.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/roobir/f12/internal/release"
)

type binary struct {
	version   release.Version
	sha256    string
	path      string
	fromImage bool
}

// id identifies the content, so a rebuilt image with the same version gets a fresh trial.
func (b binary) id() string { return b.version.String() + "+" + b.sha256[:min(12, len(b.sha256))] }

const (
	linkName   = "current"
	filePrefix = "f12-"
)

var (
	errNoOverlay = errors.New("no update is installed")
	errDamaged   = errors.New("the installed file is damaged")
)

// FileName is the name of an installed binary; its manifest and signature append a suffix.
func FileName(version string) string { return filePrefix + version }

// overlay returns the binary that the current link points to.
func (l *Launcher) overlay() (binary, error) {
	if l.opt.UpdatesOff != "" {
		return binary{}, errNoOverlay
	}
	target, err := os.Readlink(filepath.Join(l.opt.BinDir, linkName))
	if errors.Is(err, fs.ErrNotExist) {
		return binary{}, errNoOverlay
	} else if err != nil {
		return binary{}, err
	}
	version, ok := strings.CutPrefix(target, filePrefix)
	if !ok {
		return binary{}, fmt.Errorf("the link points to %q", target)
	}
	return l.verify(version)
}

// verify checks an installed version's manifest. The digest is compared when the file is loaded.
func (l *Launcher) verify(version string) (binary, error) {
	v, err := release.ParseVersion(version) // also rules out path separators
	if err != nil {
		return binary{}, err
	}
	path := filepath.Join(l.opt.BinDir, FileName(version))
	raw, err := os.ReadFile(path + "." + release.ManifestName)
	if err != nil {
		return binary{}, err
	}
	signature, err := os.ReadFile(path + "." + release.SignatureName)
	if err != nil {
		return binary{}, err
	}
	m, err := release.Verify(raw, string(signature), l.opt.Keys)
	if err != nil {
		return binary{}, err
	}
	if m.Version != version {
		return binary{}, fmt.Errorf("the manifest is for %s, the file is named %s", m.Version, version)
	}
	if err := l.opt.Install.Compatible(v); err != nil {
		return binary{}, err
	}
	if m.Engine != l.opt.Install.Engine {
		return binary{}, fmt.Errorf("F12 %s was built for engine %s, this image has %s", version, m.Engine, l.opt.Install.Engine)
	}
	a, ok := m.Artifacts[l.opt.Install.Platform]
	if !ok {
		return binary{}, fmt.Errorf("F12 %s has no binary for %s", version, l.opt.Install.Platform)
	}
	return binary{version: v, sha256: a.SHA256, path: path}, nil
}

// point makes version current in one atomic step; an empty version returns to the image.
func (l *Launcher) point(version string) error {
	link := filepath.Join(l.opt.BinDir, linkName)
	if version == "" {
		if err := os.Remove(link); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return syncDir(l.opt.BinDir)
	}
	next := link + ".next"
	_ = os.Remove(next) // from an interrupted attempt
	if err := os.Symlink(FileName(version), next); err != nil {
		return err
	}
	if err := os.Rename(next, link); err != nil {
		return err
	}
	return syncDir(l.opt.BinDir)
}

// removeOlder deletes installed versions below the running one and the link to them.
func (l *Launcher) removeOlder(running binary) error {
	entries, err := os.ReadDir(l.opt.BinDir)
	if err != nil {
		return err
	}
	if current, err := l.overlay(); err != nil || current.version.Compare(running.version) < 0 {
		if err := l.point(""); err != nil {
			return err
		}
	}
	for _, e := range entries {
		name, ok := strings.CutPrefix(e.Name(), filePrefix)
		name = strings.TrimSuffix(strings.TrimSuffix(name, "."+release.ManifestName), "."+release.SignatureName)
		v, err := release.ParseVersion(name)
		if !ok || err != nil || v.Compare(running.version) >= 0 {
			continue
		}
		if err := os.Remove(filepath.Join(l.opt.BinDir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
