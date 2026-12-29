// Package openapi turns a description of an API (OpenAPI 3, or Swagger 2) into a list of endpoints. It never loads anything that
// a description refers to: everything has to be in the one file.
package openapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/token"
)

// MaxFile is the largest description, in bytes.
const MaxFile = 8 << 20

type object = map[string]any

// document is a description with its notes for the reader.
type document struct {
	root  object
	old   bool // Swagger 2
	notes []string
	noted map[string]bool
	size  int // of the schemas so far
}

func open(raw []byte) (*document, error) {
	if len(raw) > MaxFile {
		return nil, fmt.Errorf("the file is larger than %d MB", MaxFile>>20)
	}
	raw = bytes.TrimPrefix(bytes.TrimSpace(raw), []byte("\xef\xbb\xbf"))
	if len(raw) == 0 {
		return nil, errors.New("the file is empty")
	}
	if raw[0] != '{' {
		var err error
		if raw, err = fromYAML(raw); err != nil {
			return nil, err
		}
	}
	d := &document{noted: map[string]bool{}}
	if err := json.Unmarshal(raw, &d.root); err != nil {
		return nil, fmt.Errorf("the file cannot be read: %w", err)
	}
	version, _ := d.root["openapi"].(string)
	old, _ := d.root["swagger"].(string)
	d.old = old == "2.0"
	if !strings.HasPrefix(version, "3.") && !d.old {
		return nil, errors.New("this is not an OpenAPI 3 or Swagger 2.0 description")
	}
	return d, nil
}

// fromYAML refuses aliases: a small file could become a huge one.
func fromYAML(raw []byte) ([]byte, error) {
	for _, t := range lexer.Tokenize(string(raw)) {
		if t.Type == token.AliasType {
			return nil, errors.New("this YAML uses aliases (*name), which F12 does not follow; convert the file to JSON first")
		}
	}
	out, err := yaml.YAMLToJSON(raw)
	if err != nil {
		return nil, errors.New("the file is neither JSON nor YAML that can be read")
	}
	return out, nil
}

func (d *document) note(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	if !d.noted[text] && len(d.notes) < 50 {
		d.noted[text] = true
		d.notes = append(d.notes, text)
	}
}

// find follows a reference such as #/components/schemas/User.
func (d *document) find(ref string) any {
	path, local := strings.CutPrefix(ref, "#/")
	if !local {
		d.note("%s is in another file, so what it describes is missing here", ref)
		return nil
	}
	var at any = d.root
	for part := range strings.SplitSeq(path, "/") {
		if x, err := url.PathUnescape(part); err == nil {
			part = x
		}
		m, _ := at.(object)
		at = m[strings.NewReplacer("~1", "/", "~0", "~").Replace(part)]
	}
	return at
}

// follow returns an object, or the one that it refers to.
func (d *document) follow(v any) object {
	for range 20 {
		m, _ := v.(object)
		ref, is := m["$ref"].(string)
		if !is {
			return m
		}
		v = d.find(ref)
	}
	return nil
}

func text(m object, key string) string { s, _ := m[key].(string); return s }
func yes(m object, key string) bool    { b, _ := m[key].(bool); return b }
func list(m object, key string) []any  { l, _ := m[key].([]any); return l }
func sub(m object, key string) object  { x, _ := m[key].(object); return x }

// base is the path before all others.
func (d *document) base() string {
	address := text(d.root, "basePath")
	if servers := list(d.root, "servers"); len(servers) > 0 {
		first, _ := servers[0].(object)
		address = text(first, "url")
		for name, v := range sub(first, "variables") {
			m, _ := v.(object)
			address = strings.ReplaceAll(address, "{"+name+"}", text(m, "default"))
		}
		if len(servers) > 1 {
			d.note("the file names several servers; the paths are those of the first one, %s", address)
		}
	}
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.TrimRight(u.Path, "/")
}
