// Package launcher is PID 1 of an F12 container. It runs the newest trustworthy f12 binary, puts
// every new one on trial and goes back to the last good one by itself when the trial fails.
package launcher

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/roobir/f12/internal/release"
)

// Environment variables that tell f12 about the image it runs in.
const (
	ImageVar  = "F12_LAUNCHER_IMAGE"
	EngineVar = "F12_LAUNCHER_ENGINE"
)

// Options configure a Launcher. The durations are fields so that tests need not wait.
type Options struct {
	BinDir string // /data/bin
	RunDir string // sockets, on tmpfs
	Image  string // path of the f12 binary in the image
	Args   []string
	Env    []string

	Install release.Installation // Running is ignored
	Keys    []ed25519.PublicKey
	// UpdatesOff explains why this installation never uses overlay binaries; empty allows them.
	UpdatesOff string

	ReadyWithin   time.Duration // from start, or from the end of a migration, to ready
	MigrateWithin time.Duration
	Probation     time.Duration // a new binary must survive this long after becoming ready
	MaxStarts     int           // starts during probation before it is given up
	StopWithin    time.Duration
	FirstRetry    time.Duration
}

// Launcher owns /data/bin and the f12 process.
type Launcher struct {
	opt     Options
	image   binary
	changed chan struct{} // a new binary was activated

	mu      sync.Mutex
	state   state
	running binary
	onTrial bool
}

// New reads the persistent state and identifies the binary in the image.
func New(opt Options) (*Launcher, error) {
	sum, err := hashFile(opt.Image)
	if err != nil {
		return nil, fmt.Errorf("the image has no usable f12 binary: %w", err)
	}
	l := &Launcher{opt: opt, changed: make(chan struct{}, 1), state: newState(),
		image: binary{version: opt.Install.Image, sha256: sum, path: opt.Image, fromImage: true}}
	if opt.UpdatesOff != "" {
		return l, nil
	}
	if err := os.MkdirAll(opt.BinDir, 0o700); err != nil {
		return nil, err
	}
	if s, err := loadState(l.statePath()); err != nil {
		slog.Error("starting without the update history", "err", err) // a bad update fails its trial again
	} else {
		l.state = s
	}
	return l, nil
}

// choose returns the newest candidate that is not quarantined. An image wins a tie, so a volume
// can never hold back a container that was just updated. The caller holds l.mu.
func (l *Launcher) choose() binary {
	overlay, err := l.overlay()
	if err != nil {
		if !errors.Is(err, errNoOverlay) {
			slog.Warn("ignoring the installed update", "err", err)
		}
		return l.image
	}
	_, overlayBad := l.state.Quarantined[overlay.id()]
	_, imageBad := l.state.Quarantined[l.image.id()]
	if overlayBad || (overlay.version.Compare(l.image.version) <= 0 && !imageBad) {
		return l.image
	}
	return overlay
}

// reject quarantines a binary that failed its trial, if there is another one to run instead.
func (l *Launcher) reject(b binary, reason error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.opt.UpdatesOff != "" {
		return // there is no other one
	}
	// A binary that has worked before is not the cause of a failure, unless its file is damaged.
	if l.state.KnownGood == b.id() && !errors.Is(reason, errDamaged) {
		return
	}
	l.state.Quarantined[b.id()] = reason.Error()
	delete(l.state.Starts, b.id())
	if !b.fromImage {
		if err := l.point(l.state.popPrevious(b.version.String())); err != nil {
			slog.Error("the link to the failed update stays; its quarantine keeps it from running", "err", err)
		}
	}
	if next := l.choose(); next.id() == b.id() { // nothing else to run
		delete(l.state.Quarantined, b.id())
	} else {
		l.state.Alert = &Alert{Version: b.version.String(), Instead: next.version.String(), Reason: reason.Error(), At: time.Now().UTC()}
	}
	l.remember()
}

// promote ends a successful trial and removes binaries that can no longer win.
func (l *Launcher) promote(b binary) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onTrial = false
	l.state.KnownGood, l.state.Starts = b.id(), map[string]int{}
	// b itself stays listed if a newer version was activated just now.
	l.state.Previous = slices.DeleteFunc(l.state.Previous, func(v string) bool {
		p, err := release.ParseVersion(v)
		return err != nil || p.Compare(b.version) < 0
	})
	l.remember()
	if err := l.removeOlder(b); err != nil {
		slog.Warn("removing old versions", "err", err)
	}
}
