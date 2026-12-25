package upgrade

// A bundle from one container to another, with only what the read-only image offers.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundleBetweenContainers(t *testing.T) {
	from := start(t)
	from.setUp()
	from.addSite("app.test")
	dir := t.TempDir()
	pass := filepath.Join(dir, "passphrase")
	if err := os.WriteFile(pass, []byte("a long passphrase\n"), 0o644); err != nil { // read by F12's user in the container
		t.Fatal(err)
	}
	from.docker("cp", pass, from.name+":/data/passphrase")
	from.docker("exec", from.name, "f12", "bundle", "export", "-out", "/data/f12.bundle", "-passphrase-file", "/data/passphrase")
	from.docker("cp", from.name+":/data/f12.bundle", dir+"/f12.bundle")

	other := strings.ToLower("f12-" + t.Name() + "-other")
	from.place(other, os.Getenv("F12_IMAGE"))
	from.docker("cp", pass, other+":/data/passphrase")
	from.eventually("the other F12", func() bool {
		return exec.Command("docker", "exec", other, "f12-launcher", "health").Run() == nil
	})
	file, err := os.ReadFile(dir + "/f12.bundle")
	if err != nil {
		t.Fatal(err)
	}
	load := exec.Command("docker", "exec", "-i", other, "f12", "bundle", "import", "-replace", "-passphrase-file", "/data/passphrase", "-")
	load.Stdin = bytes.NewReader(file)
	if out, err := load.CombinedOutput(); err != nil || !strings.Contains(string(out), "Loaded as a draft") {
		t.Fatalf("import: %v %s", err, out)
	}

	original := from.name
	t.Cleanup(func() { from.name = original }) // runs before the one that removes it
	from.name, from.admin, from.public = other, other+":8181", other+":8443"
	from.setUp() // a new installation with its own administrator
	if err := from.call("POST", "publish", map[string]string{"comment": "imported"}, nil); err != nil {
		t.Fatal(err)
	}
	from.siteWorks("app.test")
}
