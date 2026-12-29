package main

// The requests that the hub tests a patch with. They are templates of the scanner Nuclei.

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
)

// attack is a request as it goes over the line, with line breaks as in the template.
type attack struct {
	Method string      `json:"method"`
	Path   string      `json:"path"`
	Header [][2]string `json:"header"`
	Body   []byte      `json:"body,omitempty"` // some are not text
}

type template struct {
	Variables map[string]any `yaml:"variables"`
	HTTP      []struct {
		Raw     []string          `yaml:"raw"`
		Method  string            `yaml:"method"`
		Path    []string          `yaml:"path"`
		Headers map[string]string `yaml:"headers"`
		Body    string            `yaml:"body"`
	} `yaml:"http"`
}

var (
	hexText  = regexp.MustCompile(`\{\{hex_decode\("([0-9a-fA-F]+)"\)\}\}`)
	anything = regexp.MustCompile(`\{\{[^}]*\}\}`)
)

func fill(text string) string {
	text = strings.NewReplacer("{{Hostname}}", "example.com", "{{BaseURL}}", "", "{{RootURL}}", "").Replace(text)
	text = hexText.ReplaceAllStringFunc(text, func(m string) string {
		raw, _ := hex.DecodeString(hexText.FindStringSubmatch(m)[1])
		return string(raw)
	})
	return anything.ReplaceAllString(text, "abc123")
}

// attacksFor finds the test of a patch. The hub names its folders in more than one way.
func attacksFor(hub, name string) ([]attack, error) {
	root := filepath.Join(hub, ".appsec-tests")
	folders, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	out := []attack{}
	for _, f := range folders {
		if short := strings.TrimPrefix(strings.ToLower(f.Name()), "vpatch-"); short != strings.ToLower(name) && !strings.HasPrefix(short, strings.ToLower(name)+"-") {
			continue
		}
		files, err := filepath.Glob(filepath.Join(root, f.Name(), "*.yaml"))
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				return nil, err
			}
			var t template
			if err := yaml.Unmarshal(raw, &t); err != nil {
				return nil, err
			}
			out = append(out, t.attacks()...)
		}
	}
	return out, nil
}

func (t template) attacks() []attack {
	out := []attack{}
	for _, h := range t.HTTP {
		for _, raw := range h.Raw {
			out = append(out, parse(fill(raw)))
		}
		for _, path := range h.Path {
			a := attack{Method: h.Method, Path: fill(path), Body: []byte(fill(h.Body))}
			for k, v := range h.Headers {
				a.Header = append(a.Header, [2]string{k, fill(v)})
			}
			slices.SortFunc(a.Header, func(x, y [2]string) int { return strings.Compare(x[0], y[0]) })
			out = append(out, a)
		}
	}
	return out
}

func parse(raw string) attack {
	head, body, _ := strings.Cut(strings.TrimLeft(raw, "\n"), "\n\n")
	lines := strings.Split(head, "\n")
	for len(lines) > 1 && strings.HasPrefix(lines[0], "@") { // an instruction to the scanner
		lines = lines[1:]
	}
	method, rest, _ := strings.Cut(strings.TrimSpace(lines[0]), " ")
	a := attack{Method: method, Path: strings.TrimSpace(strings.TrimSuffix(rest, " HTTP/1.1"))}
	body = strings.TrimRight(body, "\n")
	for _, l := range lines[1:] {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), ":"); ok {
			a.Header = append(a.Header, [2]string{k, strings.TrimSpace(v)})
			if strings.EqualFold(k, "Content-Type") && strings.Contains(v, "multipart/") {
				body = strings.ReplaceAll(body, "\n", "\r\n") + "\r\n"
			}
		}
	}
	a.Body = []byte(body)
	return a
}
