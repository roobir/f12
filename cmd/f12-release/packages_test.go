package main

// The Proxmox script checks packages by itself, with openssl and keys of its own.

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/release"
)

const script = "../../deploy/lxc/f12-lxc.sh"

func TestPackagesAreSigned(t *testing.T) {
	public, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := signPackages(dir, "1.2.3", key); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, sumsName)); err == nil {
		t.Error("a release without packages has a list of them")
	}
	if err := os.WriteFile(filepath.Join(dir, "f12_linux_amd64.tar.gz"), []byte("package"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := signPackages(dir, "1.2.3", key); err != nil {
		t.Fatal(err)
	}
	sums, err1 := os.ReadFile(filepath.Join(dir, sumsName))
	signature, err2 := os.ReadFile(filepath.Join(dir, sumsSignatureName))
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	if got := string(sums); !regexp.MustCompile(`^# F12 1\.2\.3\n[0-9a-f]{64}  f12_linux_amd64\.tar\.gz\n$`).MatchString(got) {
		t.Errorf("list %q", got)
	}
	if err := release.CheckSignature(release.PackagesContext, sums, string(signature), []ed25519.PublicKey{public}); err != nil {
		t.Error(err)
	}
}

func TestTheProxmoxScriptTrustsTheSameKeys(t *testing.T) {
	raw, err1 := os.ReadFile(script)
	keys, err2 := os.ReadFile("../../deploy/release-keys.txt")
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	_, list, _ := strings.Cut(string(raw), "KEYS=(")
	list, _, _ = strings.Cut(list, ")")
	want := slices.DeleteFunc(strings.Split(strings.TrimSpace(string(keys)), "\n"), func(l string) bool { return strings.HasPrefix(l, "#") })
	if got := strings.Fields(strings.ReplaceAll(list, `"`, "")); !slices.Equal(got, want) {
		t.Errorf("the script trusts %q, releases are signed with %q", got, want)
	}
	if !strings.Contains(string(raw), "printf '"+strings.ReplaceAll(release.PackagesContext, "\n", `\n`)+"'") {
		t.Error("the script checks another kind of signature")
	}
}
