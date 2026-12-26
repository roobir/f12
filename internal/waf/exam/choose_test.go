package exam

// Makes crs.json from the tests of the Core Rule Set, which are under the Apache License 2.0, as is the
// choice made here: go test -tags no_fs_access -run TestChoose ./internal/waf/exam -update
// with F12_RULES and F12_RULES_TESTS as scripts/fetch-rules.sh fills them.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
)

var update = flag.Bool("update", false, "write the files again instead of comparing them")

// kindsOf has what each group of rules looks for. The other groups judge how a request is written.
var kindsOf = map[string]string{"930": "file", "931": "file", "932": "command", "933": "code", "934": "code", "941": "script", "942": "sql", "944": "code"}

// level1 are the rules that every site uses. The tests of higher levels are often no attacks, only unusual text.
func level1(t *testing.T, dir string) (names map[int]string) {
	t.Helper()
	names = map[int]string{}
	files, _ := filepath.Glob(filepath.Join(dir, "rules", "REQUEST-9*.conf"))
	id, msg := regexp.MustCompile(`"?id:(\d+)`), regexp.MustCompile(`msg:'([^']+)'`)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range strings.Split(string(raw), "\n\n") {
			i, m := id.FindStringSubmatch(rule), msg.FindStringSubmatch(rule)
			if i != nil && m != nil && strings.Contains(rule, "paranoia-level/1") {
				var n int
				_, _ = fmt.Sscan(i[1], &n)
				names[n] = m[1]
			}
		}
	}
	return names
}

type ruleTests struct {
	Tests []struct {
		ID     int `yaml:"test_id"`
		Stages []struct {
			Input struct {
				Method, Data string
				URI          string            `yaml:"uri"`
				Headers      map[string]string `yaml:"headers"`
				Raw          string            `yaml:"encoded_request"`
			} `yaml:"input"`
			Output struct {
				Log struct {
					Expect []int `yaml:"expect_ids"`
				} `yaml:"log"`
			} `yaml:"output"`
		} `yaml:"stages"`
	} `yaml:"tests"`
}

func TestChoose(t *testing.T) {
	rules, tests := os.Getenv("F12_RULES"), os.Getenv("F12_RULES_TESTS")
	if rules == "" || tests == "" {
		t.Skip("F12_RULES and F12_RULES_TESTS are not set")
	}
	names, chosen := level1(t, rules), []Case{}
	for _, id := range slices.Sorted(func(yield func(int) bool) {
		for n := range names {
			if !yield(n) {
				return
			}
		}
	}) {
		found, _ := filepath.Glob(filepath.Join(tests, "REQUEST-*", fmt.Sprintf("%d.yaml", id)))
		kind := kindsOf[fmt.Sprint(id)[:3]]
		if len(found) != 1 || kind == "" {
			continue
		}
		var f ruleTests
		raw, err := os.ReadFile(found[0])
		if err == nil {
			err = yaml.Unmarshal(raw, &f)
		}
		if err != nil {
			t.Log(err)
			continue
		}
		for _, c := range f.Tests {
			in := c.Stages[0].Input
			ordinary := len(c.Stages) == 1 && in.Raw == "" && slices.Contains([]string{"", "GET", "POST"}, in.Method) && len(in.Data) < 2000 &&
				strings.HasPrefix(in.URI, "/") && !strings.ContainsAny(in.URI, " \t\r\n#") && utf8.ValidString(in.Data+in.URI) && !strings.Contains(in.Data+in.URI, "{{ ")
			if !ordinary || !slices.Contains(c.Stages[0].Output.Log.Expect, id) {
				continue
			}
			x := Case{ID: fmt.Sprintf("crs-%d-%d", id, c.ID), Kind: kind, About: names[id], Method: in.Method, Path: in.URI, Body: in.Data, Headers: map[string]string{}}
			if x.Method == "" {
				x.Method = "GET"
			}
			for k, v := range in.Headers {
				if !slices.Contains([]string{"host", "accept", "content-length", "connection"}, strings.ToLower(k)) && !strings.Contains(v, "OWASP CRS") {
					x.Headers[k] = v
				}
			}
			chosen = append(chosen, x)
			break
		}
	}
	lines := []string{}
	for _, c := range chosen {
		var b strings.Builder
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		if err := e.Encode(c); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, "  "+strings.TrimSpace(b.String()))
	}
	golden(t, "crs.json", "[\n"+strings.Join(lines, ",\n")+"\n]\n")
}

// golden compares a file with what it should be, or writes it.
func golden(t *testing.T, name, want string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(name, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if have, err := os.ReadFile(name); err != nil || string(have) != want {
		t.Errorf("%s is not up to date (%v); run this test with -update", name, err)
	}
}
