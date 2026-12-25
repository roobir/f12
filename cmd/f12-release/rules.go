package main

// Signing a pack of firewall rules.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/rules"
)

// signRules writes one signed file with all firewall rules in dir.
func signRules(keyFile, dir string, m rulepack.Manifest) error {
	if _, err := release.ParseVersion(m.MinF12); err != nil {
		return errors.Join(errors.New("-min is required: the oldest F12 whose tests pass with these rules"), err)
	}
	key, err := readKey(keyFile)
	if err != nil {
		return err
	}
	p, err := rulepack.FromDir(dir, m)
	if err != nil {
		return err
	}
	p.Sign(key)
	archive, err := p.Archive()
	if err != nil {
		return err
	}
	if _, err := rulepack.Read(archive); err != nil { // as F12 will
		return err
	}
	path := filepath.Join(dir, rules.FileName(p.Manifest.Version))
	fmt.Println(path)
	return os.WriteFile(path, archive, 0o644) //nolint:gosec // public
}
