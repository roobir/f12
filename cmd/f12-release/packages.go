package main

// Packages for machines without containers. A shell script with openssl checks them, so they have a
// plain list of checksums instead of the JSON manifest.

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/roobir/f12/internal/release"
)

// Names in a release, also used by deploy/lxc/f12-lxc.sh.
const (
	sumsName          = "SHA256SUMS"
	sumsSignatureName = "SHA256SUMS.sig"
)

// signPackages signs the checksums of all packages in dir. The first line names the version, so an
// old list cannot pass for that of a newer release.
func signPackages(dir, version string, key ed25519.PrivateKey) error {
	files, err := filepath.Glob(filepath.Join(dir, "f12_*_*.tar.gz"))
	if err != nil || len(files) == 0 {
		return err
	}
	var list strings.Builder
	fmt.Fprintf(&list, "# F12 %s\n", version)
	for _, path := range files {
		a, err := describe(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&list, "%s  %s\n", a.SHA256, a.File)
	}
	signature := release.SignFor(release.PackagesContext, []byte(list.String()), key)
	return errors.Join(
		os.WriteFile(filepath.Join(dir, sumsName), []byte(list.String()), 0o644),           //nolint:gosec // public
		os.WriteFile(filepath.Join(dir, sumsSignatureName), []byte(signature+"\n"), 0o644)) //nolint:gosec // public
}
