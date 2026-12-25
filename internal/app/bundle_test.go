package app

// The commands for bundles.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

func installation(t *testing.T) (Config, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	c := Config{DataDir: dir, Key: secrets.KeySource{Generated: filepath.Join(dir, "secrets.key")}}
	box, err := c.Key.Box()
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), dir, box)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return c, st
}

func TestBundleCommands(t *testing.T) {
	from, st := installation(t)
	to, target := installation(t)
	member := model.Member{Address: "192.0.2.1", Port: 80, Weight: 1, State: model.MemberEnabled}
	config := &model.Config{Pools: []model.Pool{{ID: "p", Name: "web", Algorithm: "round_robin", Members: []model.Member{member}}}, Settings: model.Settings{PublicHTTPSPort: 443}}
	if err := st.ReplaceDraft(t.Context(), config); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pass, file := filepath.Join(dir, "pass"), filepath.Join(dir, "f12.bundle")
	if err := os.WriteFile(pass, []byte("a long passphrase\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	run := func(c Config, args ...string) (string, error) {
		var out bytes.Buffer
		err := Bundle(t.Context(), c, args, stdin, &out)
		return out.String(), err
	}
	for _, args := range [][]string{{"export"}, {"import", file}, {"import", "-replace", "-merge", file}, {"inspect"}, {"inspect", "-"}, {"other"}} {
		if _, err := run(from, args...); !errors.Is(err, ErrUsage) {
			t.Errorf("%v: %v", args, err)
		}
	}
	if _, err := run(from, "export", "-out", file); err == nil || !strings.Contains(err.Error(), "-passphrase-file") {
		t.Errorf("without a terminal: %v", err)
	}
	if _, err := run(from, "export", "-out", file, "-passphrase-file", pass); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the file: %v %v", info, err)
	}
	if _, err := run(from, "export", "-out", file, "-passphrase-file", pass); err == nil {
		t.Error("an existing file was overwritten")
	}
	if out, err := run(Config{}, "inspect", "-passphrase-file", pass, file); err != nil || !strings.Contains(out, "1  web") {
		t.Errorf("inspect: %q %v", out, err)
	}
	if out, err := run(to, "import", "-replace", "-lab", "-passphrase-file", pass, file); err != nil || !strings.Contains(out, "draft") {
		t.Errorf("import: %q %v", out, err)
	}
	if c, err := target.Draft(t.Context()); err != nil || len(c.Pools) != 1 || c.Pools[0].Members[0].State != model.MemberOffline {
		t.Errorf("the draft: %+v %v", c, err)
	}
}
