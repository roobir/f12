package launcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func (r *rig) activate(version string) {
	r.t.Helper()
	if err := r.l.Activate(version); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) linked() string {
	target, _ := os.Readlink(filepath.Join(r.opt.BinDir, linkName))
	return target
}

func TestUpdateSurvivesARestart(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.boot()
	r.settled("1.4.0")
	r.install("1.4.1", "ok")
	r.activate("1.4.1")
	r.settled("1.4.1")
	r.stop()
	r.boot()
	r.settled("1.4.1")
}

func TestFailedUpdatesAreUndone(t *testing.T) {
	for _, behaviour := range []string{"crash", "hang", "crash-later"} {
		t.Run(behaviour, func(t *testing.T) {
			r := newRig(t, "1.4.0", "ok")
			r.boot()
			r.settled("1.4.0")
			r.install("1.4.1", "ok")
			r.activate("1.4.1")
			r.settled("1.4.1")
			r.install("1.4.2", behaviour)
			r.activate("1.4.2")
			r.until("the return to 1.4.1", func(s Status) bool { return s.Running == "1.4.1" && s.Alert != nil })
			if a := r.l.Status().Alert; a.Version != "1.4.2" || a.Instead != "1.4.1" || a.Reason == "" {
				t.Errorf("alert %+v", a)
			}
			if r.linked() != "f12-1.4.1" {
				t.Errorf("current points to %q", r.linked())
			}
			r.stop()
			r.boot() // the bad version must stay out after a restart
			r.settled("1.4.1")
		})
	}
}

func TestFailureDuringAnEarlierTrial(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.opt.Probation = time.Minute // 1.4.1 and 1.4.2 are both still on trial when 1.4.3 fails
	r.boot()
	for _, v := range []string{"1.4.0", "1.4.1", "1.4.2"} {
		if v != "1.4.0" {
			r.install(v, "ok")
			r.activate(v)
		}
		r.until(v, func(s Status) bool { return s.Running == v })
	}
	r.install("1.4.3", "crash")
	r.activate("1.4.3")
	r.until("the return to 1.4.2", func(s Status) bool { return s.Running == "1.4.2" && s.Alert != nil && s.Alert.Version == "1.4.3" })
}

func TestSlowMigrationIsNotAFailure(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.boot()
	r.settled("1.4.0")
	r.install("1.5.0", "migrate")
	r.activate("1.5.0")
	r.settled("1.5.0")
}

func TestNewestWins(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.boot()
	r.settled("1.4.0")
	r.install("1.4.1", "ok")
	r.activate("1.4.1")
	r.settled("1.4.1")
	r.stop()

	r.setImage("1.4.2", "ok") // a newer image must not be shadowed by the volume
	r.boot()
	r.settled("1.4.2")
	if _, err := os.Stat(filepath.Join(r.opt.BinDir, "f12-1.4.1")); !os.IsNotExist(err) || r.linked() != "" {
		t.Errorf("the old update was kept: %v, link %q", err, r.linked())
	}
	r.stop()

	r.install("1.4.4", "ok")
	r.boot()
	r.settled("1.4.2") // installed but never activated
	r.activate("1.4.4")
	r.settled("1.4.4")
	r.stop()
	r.setImage("1.4.3", "ok") // an older image than the update
	r.boot()
	r.settled("1.4.4")
}

func TestBrokenImageFallsBackToTheUpdate(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.boot()
	r.settled("1.4.0")
	r.install("1.4.1", "ok")
	r.activate("1.4.1")
	r.settled("1.4.1")
	r.stop()
	r.setImage("1.4.2", "crash")
	r.boot()
	r.until("the fallback", func(s Status) bool { return s.Running == "1.4.1" && s.Alert != nil && s.Alert.Version == "1.4.2" })
	r.stop()
	r.setImage("1.4.2", "ok") // rebuilt with the same version: judged again
	r.boot()
	r.settled("1.4.2")
}

func TestDeliberateRestartsAreNotCrashes(t *testing.T) {
	r := newRig(t, "1.4.0", "ok")
	r.boot()
	r.settled("1.4.0")
	r.install("1.4.1", "ok")
	r.activate("1.4.1")
	for range 5 {
		r.until("1.4.1", func(s Status) bool { return s.Running == "1.4.1" })
		r.stop()
		r.boot()
	}
	r.settled("1.4.1")
}
