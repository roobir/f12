package launcher

// What must never run, whatever is in /data/bin.

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/release"
)

func TestUntrustedBinariesNeverRun(t *testing.T) {
	_, foreign, _ := ed25519.GenerateKey(nil)
	for name, prepare := range map[string]func(*rig){
		"changed after signing": func(r *rig) {
			r.install("1.4.1", "ok")
			f, _ := os.OpenFile(filepath.Join(r.opt.BinDir, "f12-1.4.1"), os.O_APPEND|os.O_WRONLY, 0)
			f.WriteString("x")
			f.Close()
		},
		"foreign key":  func(r *rig) { own := r.key; r.key = foreign; r.install("1.4.1", "ok"); r.key = own },
		"other engine": func(r *rig) { r.install("1.4.1", "ok", func(m *release.Manifest) { m.Engine = "e2" }) },
		"renamed":      func(r *rig) { r.install("1.4.1", "ok", func(m *release.Manifest) { m.Version = "1.4.0" }) },
		"no manifest": func(r *rig) {
			r.install("1.4.1", "ok")
			os.Remove(filepath.Join(r.opt.BinDir, "f12-1.4.1.manifest.json"))
		},
		"different product": func(r *rig) { r.install("1.4.1", "ok", func(m *release.Manifest) { m.Product = "other" }) },
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, "1.4.0", "ok")
			prepare(r)
			if err := os.Symlink("f12-1.4.1", filepath.Join(r.opt.BinDir, linkName)); err != nil { // as an intruder would
				t.Fatal(err)
			}
			r.boot()
			r.settled("1.4.0")
		})
	}
}

func TestOtherMajorIsRefused(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.install("2.0.0", "ok")
	r.boot()
	r.settled("1.4.0")
	if err := r.l.Activate("2.0.0"); err == nil || !strings.Contains(err.Error(), "container image") {
		t.Errorf("activating a new major version: %v", err)
	}
	for _, v := range []string{"../../bin/sh", "1.4.9", "1.4.0"} {
		if err := r.l.Activate(v); err == nil {
			t.Errorf("%q was activated", v)
		}
	}
}

func TestUpdatesOffIgnoresTheVolume(t *testing.T) {
	r := newRig(t, "1.4.0", "crash-later") // crashes must not need any state either
	r.install("1.4.1", "ok")
	if err := os.Symlink("f12-1.4.1", filepath.Join(r.opt.BinDir, linkName)); err != nil {
		t.Fatal(err)
	}
	r.opt.UpdatesOff = "self-update is disabled"
	r.boot()
	r.until("the image version", func(s Status) bool { return s.Running == "1.4.0" })
	if err := r.l.Activate("1.4.1"); err == nil {
		t.Error("an update was activated although updates are off")
	}
	if _, err := os.Stat(filepath.Join(r.opt.BinDir, "state.json")); !os.IsNotExist(err) {
		t.Errorf("state was written: %v", err)
	}
}
