package launcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// state survives container restarts, so a crash loop cannot reset its own counter.
type state struct {
	KnownGood   string            `json:"knownGood"` // the last binary that passed its trial
	Previous    []string          `json:"previous"`  // overlay versions to return to, latest last
	Starts      map[string]int    `json:"starts"`    // starts of binaries on trial
	Quarantined map[string]string `json:"quarantined"`
	Alert       *Alert            `json:"alert,omitempty"`
}

// Alert tells the administrator that an update was undone.
type Alert struct {
	Version string    `json:"version"`
	Instead string    `json:"instead"`
	Reason  string    `json:"reason"`
	At      time.Time `json:"at"`
}

func loadState(path string) (state, error) {
	s := newState()
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	} else if err != nil {
		return s, err
	}
	err = json.Unmarshal(raw, &s)
	if err == nil && (s.Starts == nil || s.Quarantined == nil) {
		err = errors.New("a field is missing")
	}
	if err != nil {
		return s, fmt.Errorf("%s is damaged: %w", path, err)
	}
	return s, nil
}

func newState() state { return state{Starts: map[string]int{}, Quarantined: map[string]string{}} }

func (s state) write(path string) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(path, raw)
}

// replaceFile swaps a file so that a power cut leaves either the old or the new content.
func replaceFile(path string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // a no-op after the rename
	_, err = f.Write(raw)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// popPrevious returns the update that ran before the failed one, or "" for the image. The failed
// one can be listed itself, if the power went out halfway through an activation.
func (s *state) popPrevious(failed string) string {
	for n := len(s.Previous); n > 0; n-- {
		last := s.Previous[n-1]
		s.Previous = s.Previous[:n-1]
		if last != failed {
			return last
		}
	}
	return ""
}

func (l *Launcher) statePath() string { return filepath.Join(l.opt.BinDir, "state.json") }

// save persists the state. Without overlays there is nothing to remember and /data may be absent.
func (l *Launcher) save() error {
	if l.opt.UpdatesOff != "" {
		return nil
	}
	return l.state.write(l.statePath())
}

// remember saves what the launcher decided by itself. A full disk must not stop a proxy that
// works, so a failure is only logged: the decision holds until the container restarts.
func (l *Launcher) remember() {
	if err := l.save(); err != nil {
		slog.Error("the update state could not be saved", "err", err)
	}
}
