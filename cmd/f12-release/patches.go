package main

// Signing a list of virtual patches.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rules"
)

// signPatches writes one signed file with the list that is part of this source code, which its tests have checked.
func signPatches(keyFile, dir string, o patch.Offer) error {
	if _, err := release.ParseVersion(o.MinF12); err != nil {
		return errors.Join(errors.New("-min is required: the oldest F12 that understands these patches"), err)
	}
	key, err := readKey(keyFile)
	if err != nil {
		return err
	}
	c := patch.BuiltIn()
	raw, err := patch.Sign(c, o, key)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, rules.PatchFile(c.Version))
	fmt.Println(path)
	return os.WriteFile(path, raw, 0o644) //nolint:gosec // public
}
