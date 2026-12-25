package rulepack

// The file itself: a compressed archive with the manifest, its signature and the rules.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/release"
)

const (
	// MaxArchive limits the compressed file; the Core Rule Set needs about 300 KB.
	MaxArchive = 8 << 20
	maxContent = 32 << 20 // unpacked
	maxFiles   = 500
	rulesDir   = "rules"
)

// Names become files on every host, so a pack cannot choose them freely.
var fileName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]{0,120}\.(conf|data)$`)

// ErrUnreadable means that a file is not a rule pack, or was damaged on its way.
var ErrUnreadable = errors.New("this is not a complete rule pack")

// Read takes a pack apart. It proves that the pack is complete, not that it can be trusted.
func Read(archive []byte) (*Pack, error) {
	p, err := read(archive)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnreadable, err)
	}
	return p, nil
}

func read(archive []byte) (*Pack, error) {
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	p, left := &Pack{files: map[string][]byte{}}, int64(maxContent)
	for t := tar.NewReader(io.LimitReader(z, 2*maxContent)); ; {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if left -= h.Size; h.Typeflag != tar.TypeReg || left < 0 || len(p.files) >= maxFiles {
			return nil, fmt.Errorf("%q is too large or not a file", h.Name)
		}
		body, err := io.ReadAll(t)
		if err != nil {
			return nil, err
		}
		name, isRule := strings.CutPrefix(h.Name, rulesDir+"/")
		switch {
		case h.Name == release.ManifestName:
			p.raw = body
		case h.Name == release.SignatureName:
			p.signature = string(body)
		case isRule && fileName.MatchString(name):
			p.files[name] = body
		default:
			return nil, fmt.Errorf("%q does not belong in it", h.Name)
		}
	}
	if err := json.Unmarshal(p.raw, &p.Manifest); err != nil {
		return nil, fmt.Errorf("read the manifest: %w", err)
	}
	return p, p.check()
}

// Archive is the reverse of Read.
func (p *Pack) Archive() ([]byte, error) {
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	t := tar.NewWriter(z)
	add := func(name string, body []byte) error {
		if err := t.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(body))}); err != nil {
			return err
		}
		_, err := t.Write(body)
		return err
	}
	if err := errors.Join(add(release.ManifestName, p.raw), add(release.SignatureName, []byte(p.signature))); err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(p.files)) {
		if err := add(rulesDir+"/"+name, p.files[name]); err != nil {
			return nil, err
		}
	}
	err := errors.Join(t.Close(), z.Close())
	return out.Bytes(), err
}
