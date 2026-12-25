package launcher

// Faults around an update: bad timing, power loss, a full disk and damaged files.

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// prepare returns a launcher that is not running, with 1.4.1 and 1.4.2 installed.
func prepare(t *testing.T) (r *rig, first, second binary) {
	t.Helper()
	r = newRig(t, "1.4.0", "ok")
	r.install("1.4.1", "ok")
	r.install("1.4.2", "ok")
	var err error
	if r.l, err = New(r.opt); err != nil {
		t.Fatal(err)
	}
	if first, err = r.l.verify("1.4.1"); err != nil {
		t.Fatal(err)
	}
	if second, err = r.l.verify("1.4.2"); err != nil {
		t.Fatal(err)
	}
	return r, first, second
}

func TestTrialEndsWhileTheNextUpdateIsActivated(t *testing.T) {
	r, first, second := prepare(t)
	r.l.running = first
	r.activate("1.4.2")
	r.l.promote(first)
	r.l.reject(second, errors.New("broken"))
	if got := r.l.choose(); got.id() != first.id() {
		t.Errorf("returned to %s, want 1.4.1", got.version)
	}
}

func TestPowerLossDuringActivation(t *testing.T) {
	r, first, second := prepare(t)
	// 1.4.2 was saved as the version to return to, but the link never moved on from it.
	r.l.state.Previous = []string{"1.4.1", "1.4.2"}
	if err := r.l.point("1.4.2"); err != nil {
		t.Fatal(err)
	}
	r.l.reject(second, errors.New("broken"))
	if got := r.l.choose(); got.id() != first.id() {
		t.Errorf("returned to %s, want 1.4.1", got.version)
	}
}

func TestDamagedUpdateFallsBackToTheImage(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.boot()
	r.settled("1.4.0")
	r.install("1.4.1", "ok")
	r.activate("1.4.1")
	r.settled("1.4.1")
	r.stop()
	if err := os.Truncate(filepath.Join(r.opt.BinDir, "f12-1.4.1"), 100); err != nil {
		t.Fatal(err)
	}
	r.boot()
	r.until("the image", func(s Status) bool { return s.Running == "1.4.0" && s.Alert != nil && s.Alert.Version == "1.4.1" })
}

func TestDamagedStateIsNotFatal(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	if err := os.WriteFile(filepath.Join(r.opt.BinDir, "state.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.boot()
	r.settled("1.4.0")
}

func TestUnwritableStateKeepsRunning(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	// A directory in place of the file makes every save fail, also for root and like a full disk.
	if err := os.MkdirAll(filepath.Join(r.opt.BinDir, "state.json", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	r.boot()
	r.settled("1.4.0")
}

func TestActivationWhileStartingIsRefused(t *testing.T) {
	r, _, _ := prepare(t)
	if err := r.l.Activate("1.4.1"); err == nil {
		t.Error("an update was accepted before F12 was ready")
	}
}
