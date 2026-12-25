package secrets

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func encoded(fill string) string {
	return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(fill, keySize)))
}

func TestSealBindsTheName(t *testing.T) {
	b, err := New([]byte(strings.Repeat("k", keySize)))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := b.Seal("one", []byte("value"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := b.Open("one", sealed); err != nil || string(got) != "value" {
		t.Errorf("round trip: %q %v", got, err)
	}
	if _, err := b.Open("two", sealed); err == nil {
		t.Error("a secret opened under another name")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := b.Open("one", sealed); err == nil {
		t.Error("a changed secret opened")
	}
}

func TestKeySources(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "given")
	if err := os.WriteFile(file, []byte(encoded("a")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	generated := filepath.Join(dir, "generated")
	if _, err := (KeySource{Generated: generated}).Box(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(generated); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("generated key: %v %v", info, err)
	}
	none := filepath.Join(dir, "none")
	for name, c := range map[string]struct {
		source KeySource
		ok     bool
	}{
		"file":                {KeySource{File: file, Generated: none}, true},
		"value":               {KeySource{Value: encoded("a"), Generated: none}, true},
		"generated again":     {KeySource{Generated: generated}, true},
		"both given":          {KeySource{Value: encoded("a"), File: file, Generated: none}, false},
		"differs from stored": {KeySource{File: file, Generated: generated}, false},
		"too short":           {KeySource{Value: "YWJj", Generated: none}, false},
		"missing file":        {KeySource{File: none, Generated: none}, false},
	} {
		if _, err := c.source.Box(); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}
