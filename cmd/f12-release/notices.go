// notices: the licences of everything that F12 ships, in one file. They ask for that.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

const (
	noticesFile = "THIRD_PARTY_NOTICES.txt"
	envoyFile   = "cmd/f12-release/envoy-notices.txt" // from scripts/envoy-notices.mjs
	noticesHead = `F12 contains the software below. Each part keeps its own licence. The first list names the parts;
after it follow the licence texts, each with the parts it belongs to.
Parts under the Mozilla Public License 2.0 are used unchanged. Their source is at the address beside the name, and
https://proxy.golang.org has the exact files: https://proxy.golang.org/NAME/@v/VERSION.zip
The images also hold unchanged packages of Debian, as the distroless project puts them together. Their licences are in the image under
/usr/share/doc, their sources at https://snapshot.debian.org.
F12 adds rules of its own beside the OWASP Core Rule Set, and does not change the files of the set.
Written by: go run ./cmd/f12-release notices
`
	ruler = "================================================================================"
)

var licenceName = regexp.MustCompile(`(?i)^(licen[cs]e|copying|copyright|notice|patents)`)

// A part is something F12 ships that somebody else made.
type part struct {
	name, version, source string
	files                 []string // its licence texts
	licence               string   // as its own description says; empty: read it from the texts
}

func (p part) String() string { return strings.TrimSpace(p.name + " " + p.version) }

// parts finds everything in the programs, the attack filter, the interface and the images.
func parts(ctx context.Context, root string) ([]part, error) {
	read := func(name string) string {
		text, _ := os.ReadFile(filepath.Join(root, name))
		return strings.TrimSpace(string(text))
	}
	modules, err := goParts(ctx, root)
	if err != nil {
		return nil, err
	}
	packages, err := webParts(root)
	if err != nil {
		return nil, err
	}
	var apache []string
	for _, module := range modules {
		if module.name == "github.com/envoyproxy/go-control-plane" {
			apache = module.files // the same project and the same licence as Envoy itself
		}
	}
	envoy, _, _ := strings.Cut(strings.TrimPrefix(read("ENGINE"), "envoy-"), "-coraza-")
	all := slices.Concat([]part{
		{"Envoy", envoy, "https://github.com/envoyproxy/envoy", append(slices.Clone(apache), filepath.Join(root, envoyFile)), "Apache-2.0"},
		{"JetBrains Mono", "", "https://github.com/JetBrains/JetBrainsMono", []string{filepath.Join(root, "docs/design/fonts/LICENSE-JetBrainsMono")}, "OFL-1.1"},
		{"CrowdSec Hub", "", "https://github.com/crowdsecurity/hub", []string{filepath.Join(root, "internal/patch/LICENSE-CrowdSec-Hub")}, "MIT"}, // virtual patches come from it
		{"Go standard library", strings.TrimPrefix(runtime.Version(), "go"), "https://go.dev", []string{filepath.Join(goRoot(ctx), "LICENSE")}, ""},
	}, modules, packages)
	return all, nil
}

func goRoot(ctx context.Context) string {
	out, _ := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
	return strings.TrimSpace(string(out))
}

// goParts asks Go which modules end up in the Linux programs, which can be others than on a Mac.
func goParts(ctx context.Context, root string) ([]part, error) {
	const format = "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}"
	list := exec.CommandContext(ctx, "go", "list", "-deps", "-tags", "no_fs_access", "-f", format,
		"./cmd/f12", "./cmd/f12-launcher", "./plugins/coraza")
	list.Dir, list.Env = root, append(os.Environ(), "GOOS=linux", "CGO_ENABLED=1")
	var problem bytes.Buffer
	list.Stderr = &problem
	out, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("list the Go modules: %w: %s", err, problem.String())
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	slices.Sort(lines)
	var found []part
	for _, line := range slices.Compact(lines) {
		if name, rest, ok := strings.Cut(line, " "); ok {
			version, dir, _ := strings.Cut(rest, " ")
			found = append(found, part{name, version, "https://pkg.go.dev/" + name + "@" + version, licences(dir), ""})
		}
	}
	return found, nil
}

// webParts reads which packages are built into the interface.
func webParts(root string) ([]part, error) {
	text, err := os.ReadFile(filepath.Join(root, "web/package-lock.json"))
	if err != nil {
		return nil, err
	}
	var lock struct {
		Packages map[string]struct {
			Version       string
			License       string
			Dev, Optional bool
		}
	}
	if err := json.Unmarshal(text, &lock); err != nil {
		return nil, fmt.Errorf("read the packages of the interface: %w", err)
	}
	var found []part
	for path, entry := range lock.Packages {
		if path == "" || entry.Dev || entry.Optional {
			continue
		}
		name := path[strings.LastIndex(path, "node_modules/")+len("node_modules/"):]
		found = append(found, part{name, entry.Version, "https://www.npmjs.com/package/" + name + "/v/" + entry.Version,
			licences(filepath.Join(root, "web", path)), entry.License})
	}
	slices.SortFunc(found, func(a, b part) int { return strings.Compare(a.String(), b.String()) })
	return found, nil
}

func licences(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var files []string
	for _, entry := range entries {
		if licenceName.MatchString(entry.Name()) && entry.Type().IsRegular() {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	return files
}
