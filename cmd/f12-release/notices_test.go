// The file with the licences must name everything that is shipped, in the version that is shipped.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoticesNameEveryPart(t *testing.T) {
	root := filepath.Join("..", "..")
	text, err := os.ReadFile(filepath.Join(root, noticesFile))
	if err != nil {
		t.Fatal(err)
	}
	all, err := parts(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < 100 {
		t.Fatalf("found only %d parts", len(all))
	}
	for _, one := range all {
		if !strings.Contains(string(text), "\n- "+one.String()+"  ") {
			t.Errorf("%s is missing; run: go run ./cmd/f12-release notices", one)
		}
	}
}

func TestNoticesWriteEachTextOnce(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	first, second := write("a", "The licence\r\nof all\n"), write("b", "The licence\nof all")
	got, err := notices([]part{{"one", "1.0", "x", []string{first}, ""}, {"two", "2.0", "y", []string{second}, ""}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, "The licence\nof all") != 1 || !strings.Contains(got, "one 1.0\ntwo 2.0\n"+ruler) {
		t.Errorf("got:\n%s", got)
	}
	if _, err := notices([]part{{name: "three"}}); err == nil {
		t.Error("a part without a licence text was accepted")
	}
}
