package update

// Taking a version from another F12 instead of the release server. That one is trusted as little: the
// signature decides here too.

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
)

// Binary is what Open and Source call the program itself.
const Binary = "f12"

const maxDocument = 1 << 20

// Source hands out the files of one version: Binary, release.ManifestName and release.SignatureName.
type Source func(ctx context.Context, name string) (io.ReadCloser, error)

// Open reads a file of an installed version, for another host.
func Open(binDir, version, name string) (*os.File, error) {
	if _, err := release.ParseVersion(version); err != nil { // also rules out path separators
		return nil, err
	}
	path := filepath.Join(binDir, launcher.FileName(version))
	switch name {
	case Binary:
	case release.ManifestName, release.SignatureName:
		path += "." + name
	default:
		return nil, os.ErrNotExist
	}
	return os.Open(path)
}

// Take verifies a version from a source and stores it for the launcher.
func Take(ctx context.Context, binDir string, keys []ed25519.PublicKey, install release.Installation, version string, get Source) error {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	raw, err1 := document(ctx, get, release.ManifestName)
	signature, err2 := document(ctx, get, release.SignatureName)
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	m, err := release.Verify(raw, string(signature), keys)
	if err != nil {
		return fmt.Errorf("F12 %s: %w", version, err)
	}
	if m.Version != version {
		return fmt.Errorf("the release named %s contains F12 %s", version, m.Version)
	}
	artifact, err := install.Admit(m, time.Now())
	if err != nil {
		return err
	}
	body, err := get(ctx, Binary)
	if err != nil {
		return err
	}
	defer body.Close()
	return save(binDir, &candidate{manifest: m, raw: raw, signature: signature, artifact: artifact}, body)
}

func document(ctx context.Context, get Source, name string) ([]byte, error) {
	body, err := get(ctx, name)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return io.ReadAll(io.LimitReader(body, maxDocument))
}
