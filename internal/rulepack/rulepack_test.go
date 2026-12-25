package rulepack

// A pack from signing to the disk of a host.

import (
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/roobir/f12/internal/release"
)

const conf = "# id:7 is only a remark\nSecRule ARGS \"x\" \"id:942100,phase:2\"\nSecAction \"phase:1,\\\n    id:901001\"\n"

func sample(t *testing.T, m Manifest) *Pack {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{"VERSION": "4.26.0\n", "rules/B.conf": conf, "rules/a.data": "words", "rules/A.conf": "SecAction \"id:5\"\n", "rules/C.conf.example": "no"} {
		path := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, []byte(body), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	p, err := FromDir(dir, m)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func version(t *testing.T, s string) release.Version {
	t.Helper()
	v, err := release.ParseVersion(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSignedPackArrivesAsItWasSent(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	other, _, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	p := sample(t, Manifest{Expires: now.Add(time.Hour), MinF12: "0.2.0", Changelog: "new"})
	unsigned, err := p.Archive()
	if err != nil {
		t.Fatal(err)
	}
	p.Sign(key)
	signed, err := p.Archive()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what    string
		archive []byte
		key     ed25519.PublicKey
		running string
		now     time.Time
		ok      bool
	}{
		{"good", signed, pub, "0.2.0", now, true},
		{"not signed", unsigned, pub, "0.2.0", now, false},
		{"signed by someone else", signed, other, "0.2.0", now, false},
		{"for a newer F12", signed, pub, "0.1.9", now, false},
		{"expired", signed, pub, "0.2.0", now.Add(2 * time.Hour), false},
	} {
		got, err := Read(c.archive)
		if err != nil {
			t.Fatal(err)
		}
		if got.Ref() != p.Ref() || got.Manifest.Changelog != "new" {
			t.Errorf("%s: %+v", c.what, got.Manifest)
		}
		if err := got.Verify([]ed25519.PublicKey{c.key}, version(t, c.running), c.now); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.what, err)
		}
	}
	// The key also signs releases; one signature must not work for the other.
	p.signature = release.Sign(p.raw, key)
	if err := p.Verify([]ed25519.PublicKey{pub}, version(t, "1.0.0"), now); err == nil {
		t.Error("the signature of a release was accepted")
	}
}

func TestLoudRules(t *testing.T) {
	rules := "SecRule A \"b\" \\\n    \"id:1,\\\n    log,\\\n    pass\"\nSecAction \"id:2,nolog,auditlog,logdata:'log it'\"\nSecAction \"id:3,log\"\n#SecAction \"id:4,log\"\n"
	if got := loud(map[string][]byte{"A.conf": []byte(rules), "b.data": []byte("\"id:5,log\"")}); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("found %v", got)
	}
}

func TestIDs(t *testing.T) {
	ids := sample(t, Manifest{}).IDs()
	if len(ids) != 3 || !ids[942100] || !ids[901001] || !ids[5] {
		t.Errorf("found %v", ids)
	}
}

func TestDamagedFilesAreFoundAndReplaced(t *testing.T) {
	p, root := sample(t, Manifest{}), t.TempDir()
	i, err := p.Install(root)
	if err != nil {
		t.Fatal(err)
	}
	if paths := i.Paths(); len(paths) != 2 || filepath.Base(paths[0]) != "A.conf" {
		t.Errorf("files with rules: %v", paths)
	}
	file := i.Paths()[0]
	for what, damage := range map[string]func() error{
		"changed": func() error {
			return errors.Join(os.Chmod(file, 0o600), os.WriteFile(file, []byte("SecRuleEngine Off"), 0o600))
		},
		"removed": func() error { return os.Remove(file) },
		"added":   func() error { return os.WriteFile(filepath.Join(i.Dir, "rules", "Z.conf"), nil, 0o600) },
	} {
		if err := damage(); err != nil {
			t.Fatal(err)
		}
		if _, err := Find(root, p.Ref()); err == nil {
			t.Errorf("%s: not noticed", what)
		}
		if _, err := p.Install(root); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	if err := Prune(root, "4.99.0"); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(root); len(left) != 0 {
		t.Errorf("left after pruning: %v", left)
	}
	if err := Prune(filepath.Join(root, "missing")); err != nil {
		t.Error(err)
	}
}
