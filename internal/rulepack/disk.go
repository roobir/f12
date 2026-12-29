package rulepack

// Rules on the disk of a host, where Envoy reads them.

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/release"
)

// Installed is a pack on disk.
type Installed struct {
	Ref
	Dir string
	// Configs are the files with rules, in the order in which they must be read.
	Configs []string
	// Loud are rules that write to the error log unless told otherwise, with the whole address.
	Loud []int
	// Arguments are the rules that search the values of parameters.
	Arguments []int
	// Copies are rules that only report, see copies.go.
	Copies string
}

// Open reads the rules in a directory that is laid out like a pack on disk.
func Open(ref Ref, dir string) (Installed, error) {
	files, err := readRules(filepath.Join(dir, rulesDir))
	return Installed{Ref: ref, Dir: dir, Configs: configs(files), Loud: loud(files), Arguments: arguments(files), Copies: copies(files, filepath.Join(dir, rulesDir))}, err
}

// Paths returns the files with rules. The firewall gets each by name: it would accept a pattern that
// matches nothing, and then protect nothing.
func (i Installed) Paths() []string {
	out := make([]string, 0, len(i.Configs))
	for _, name := range i.Configs {
		out = append(out, filepath.Join(i.Dir, rulesDir, name))
	}
	return out
}

func configs[V any](files map[string]V) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(files)), func(name string) bool { return !strings.HasSuffix(name, ".conf") })
}

// Dir is where a data directory keeps rule packs. It is the same on every host, as settings name it.
func Dir(data string) string { return filepath.Join(data, "signatures", "crs") }

// Find returns the pack that ref names, if root has it and every byte is right.
func Find(root string, ref Ref) (Installed, error) {
	if _, err := release.ParseVersion(ref.Version); err != nil { // it becomes a path
		return Installed{}, err
	}
	i := Installed{Ref: ref, Dir: filepath.Join(root, ref.Version)}
	files, err := readRules(filepath.Join(i.Dir, rulesDir))
	if err != nil {
		return Installed{}, err
	}
	sums := map[string]string{}
	for name, body := range files {
		sums[name] = sum(body)
	}
	if digest(sums) != ref.Digest {
		return Installed{}, fmt.Errorf("the files of rules %s are damaged", ref.Version)
	}
	i.Configs, i.Loud, i.Arguments, i.Copies = configs(files), loud(files), arguments(files), copies(files, filepath.Join(i.Dir, rulesDir))
	return i, nil
}

// Install puts the pack below root, unless it is there already. Damaged files are replaced.
func (p *Pack) Install(root string) (Installed, error) {
	if i, err := Find(root, p.Ref()); err == nil {
		return i, nil
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return Installed{}, err
	}
	tmp, err := os.MkdirTemp(root, ".new-*")
	if err != nil {
		return Installed{}, err
	}
	defer os.RemoveAll(tmp) // a no-op after the rename
	if err := os.Mkdir(filepath.Join(tmp, rulesDir), 0o700); err != nil {
		return Installed{}, err
	}
	for name, body := range p.files {
		if err := os.WriteFile(filepath.Join(tmp, rulesDir, name), body, 0o400); err != nil {
			return Installed{}, err
		}
	}
	dir := filepath.Join(root, p.Manifest.Version)
	if err := errors.Join(os.RemoveAll(dir), os.Rename(tmp, dir)); err != nil {
		return Installed{}, err
	}
	return Find(root, p.Ref())
}

// Prune removes all packs below root except the versions in keep.
func Prune(root string, keep ...string) error {
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, e := range entries {
		if !slices.Contains(keep, e.Name()) {
			err = errors.Join(err, os.RemoveAll(filepath.Join(root, e.Name())))
		}
	}
	return err
}

func readRules(dir string) (map[string][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !fileName.MatchString(e.Name()) {
			continue // such as examples
		}
		if out[e.Name()], err = os.ReadFile(filepath.Join(dir, e.Name())); err != nil {
			return nil, err
		}
	}
	return out, nil
}
