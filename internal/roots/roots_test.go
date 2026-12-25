package roots

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/roobir/f12/internal/certs"
)

func TestPlace(t *testing.T) {
	pair, err := certs.SelfSigned("ca.test")
	if err != nil {
		t.Fatal(err)
	}
	good, bad := filepath.Join(t.TempDir(), "good"), filepath.Join(t.TempDir(), "bad")
	os.WriteFile(good, pair.Chain, 0o600)
	os.WriteFile(bad, []byte("no list"), 0o600)
	defer func(old []string) { files = old }(files)
	for name, c := range map[string]struct {
		own   string
		files []string
		want  string
	}{
		"the first one that exists": {"", []string{"/nowhere", good, bad}, string(pair.Chain)},
		"another file":              {good, []string{bad}, string(pair.Chain)},
		"a missing other file":      {"/nowhere", []string{good}, ""},
		"an unusable file":          {"", []string{bad, good}, ""},
		"none at all":               {"", nil, ""},
	} {
		t.Setenv("SSL_CERT_FILE", c.own)
		files = c.files
		dir := t.TempDir()
		err := Place(dir)
		if got, _ := os.ReadFile(File(dir)); string(got) != c.want || (err != nil) != (c.want == "") {
			t.Errorf("%s: %d bytes, %v", name, len(got), err)
		}
	}
}
