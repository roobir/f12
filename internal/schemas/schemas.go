// Package schemas keeps the JSON Schemas of endpoints on the disk of a host, where the attack filter reads them. A file has the
// name of its content, so a changed schema is another file, and settings that still run keep theirs.
package schemas

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var fileName = regexp.MustCompile(`^[0-9a-f]{64}\.json$`)

// Dir is where schemas are, beside the firewall rules. Settings name it, so it is the same on every host.
func Dir(rules string) string { return filepath.Join(filepath.Dir(rules), "schemas") }

// Name returns the name of the file for a schema.
func Name(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]) + ".json"
}

// Install writes the files that are missing or damaged. It has to be done before the filter gets settings that name them.
func Install(dir string, files map[string][]byte) error {
	if len(files) == 0 {
		return nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for name, raw := range files {
		if !fileName.MatchString(name) || Name(raw) != name { // it becomes a path, and may come from another host
			return fmt.Errorf("the schema %q is damaged", name)
		}
		path := filepath.Join(dir, name)
		if have, err := os.ReadFile(path); err == nil && Name(have) == name {
			continue
		}
		if err := write(dir, path, raw); err != nil {
			return fmt.Errorf("store a schema: %w", err)
		}
	}
	return nil
}

func write(dir, path string, raw []byte) error {
	tmp, err := os.CreateTemp(dir, ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // nothing is left of it after the rename
	_, err = tmp.Write(raw)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Prune removes all schemas that are not in any of keep.
func Prune(dir string, keep ...map[string][]byte) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, e := range entries {
		used := !fileName.MatchString(e.Name())
		for _, files := range keep {
			_, here := files[e.Name()]
			used = used || here
		}
		if !used {
			err = errors.Join(err, os.Remove(filepath.Join(dir, e.Name())))
		}
	}
	return err
}
