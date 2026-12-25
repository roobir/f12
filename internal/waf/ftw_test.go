package waf

// Reads the requests that the Core Rule Set tests itself with.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

type ftwFile struct {
	Rule  int `yaml:"rule_id"`
	Tests []struct {
		ID     int `yaml:"test_id"`
		Stages []struct {
			Input  ftwInput `yaml:"input"`
			Output struct {
				Log struct {
					Expect []int `yaml:"expect_ids"`
					Not    []int `yaml:"no_expect_ids"`
				} `yaml:"log"`
			} `yaml:"output"`
		} `yaml:"stages"`
	} `yaml:"tests"`
}

type ftwInput struct {
	Method, Version, Data string
	URI                   string            `yaml:"uri"`
	Headers               map[string]string `yaml:"headers"`
	Raw                   string            `yaml:"encoded_request"`
	Autocomplete          *bool             `yaml:"autocomplete_headers"`
}

// repeatRE is the only template the tests use.
var repeatRE = regexp.MustCompile(`\{\{ "([^"]*)" \| repeat (\d+) \}\}`)

type ftwCase struct {
	name        string
	in          ftwInput
	expect, not []int
}

func ftwCases(t *testing.T) (out []ftwCase) {
	t.Helper()
	dir := os.Getenv("F12_RULES_TESTS")
	if dir == "" {
		t.Skip("F12_RULES_TESTS is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "REQUEST-*", "*.yaml"))
	if err != nil || len(files) < 200 {
		t.Fatalf("%d test files in %s, %v", len(files), dir, err)
	}
	for _, name := range files {
		var f ftwFile
		raw, err := os.ReadFile(name)
		if err == nil {
			err = yaml.Unmarshal(raw, &f)
		}
		if err != nil {
			t.Logf("skipped: %v", err) // 4.32.0 ships one file that is not valid YAML
			continue
		}
		for _, c := range f.Tests {
			for _, stage := range c.Stages {
				if stage.Input.Raw == "" { // the others are malformed; Envoy refuses them before the filter
					stage.Input.Data = repeatRE.ReplaceAllStringFunc(stage.Input.Data, func(s string) string {
						m := repeatRE.FindStringSubmatch(s)
						n, _ := strconv.Atoi(m[2])
						return strings.Repeat(m[1], n)
					})
					out = append(out, ftwCase{fmt.Sprintf("%d-%d", f.Rule, c.ID), stage.Input, stage.Output.Log.Expect, stage.Output.Log.Not})
				}
			}
		}
	}
	return out
}
