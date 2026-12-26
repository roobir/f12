package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// ENGINE decides whether an installation can update from inside. If it stays the same while Envoy or
// the filter changes, F12 keeps the old one and says that it is up to date.
func TestEngineNamesWhatIsBuilt(t *testing.T) {
	const root = "../.."
	find := func(file, pattern string) string {
		text, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(pattern).FindSubmatch(text)
		if m == nil {
			t.Fatalf("%s does not name a version", file)
		}
		return string(m[1])
	}
	want := "envoy-" + find("deploy/docker/Dockerfile", `envoyproxy/envoy:distroless-v([0-9.]+)@`) +
		"-coraza-" + find("go.mod", `github.com/corazawaf/coraza/v3 v([0-9.]+)`)
	if got := strings.TrimSpace(find("ENGINE", `(.+)`)); got != want {
		t.Errorf("ENGINE is %s, but %s is built", got, want)
	}
}
