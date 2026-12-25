package agent

// Restarting while the control host is away.

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/xds"
)

func TestCopySurvivesARestart(t *testing.T) {
	t.Parallel()
	dir, box := t.TempDir(), testBox(t, "k")
	path := filepath.Join(dir, SettingsFile)
	body, err := (&compile.Output{}).Marshal(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCopy(dir, box)
	c.save(&settings{version: "7", body: body})
	raw, err := os.ReadFile(path)
	if info, _ := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 || bytes.Contains(raw, []byte("resources")) {
		t.Errorf("the copy has to be encrypted and private: %v", err)
	}

	a := &Agent{opt: Options{Copy: NewCopy(dir, box)}, id: &identity{}, proxy: newProxy(xds.New(), "local", dir, nil)}
	a.restore(t.Context())
	if a.proxy.received() != "7" || a.proxy.good == nil {
		t.Errorf("after a restart: %+v", a.proxy.report())
	}
	other := &Agent{opt: Options{Copy: NewCopy(dir, testBox(t, "x"))}, id: &identity{}, proxy: newProxy(xds.New(), "local", dir, nil)}
	if other.restore(t.Context()); other.proxy.good != nil {
		t.Error("another key opened the copy")
	}
	if NewCopy(dir, nil); !missing(path) {
		t.Error("switched off, the copy has to go")
	}
}

func TestRemovedHostForgetsItsSettings(t *testing.T) {
	r := newRig(t)
	if err := r.agent.connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	dir := r.agent.opt.DataDir
	r.agent.opt.Copy = NewCopy(dir, testBox(t, "k"))
	r.agent.opt.Copy.save(&settings{version: "1"})
	list, _ := r.fleet.List(t.Context())
	if _, err := r.fleet.Remove(t.Context(), list[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := r.agent.connect(t.Context()); !errors.Is(err, errShutOut) || !missing(filepath.Join(dir, SettingsFile)) {
		t.Errorf("a removed host kept its settings: %v", err)
	}
}

func testBox(t *testing.T, letter string) *secrets.Box {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat(letter, 32)))
	if err != nil {
		t.Fatal(err)
	}
	return box
}

func missing(path string) bool {
	_, err := os.Stat(path)
	return errors.Is(err, fs.ErrNotExist)
}
