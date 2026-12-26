package hosts

// What the administrator sees of an update of the other hosts, and the files for them.

import (
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/update"
)

// updateOf describes how a host gets the running version. The caller holds s.mu.
func (s *Service) updateOf(v *View) {
	if o := s.rollout; o != nil && o.version == release.Current {
		// A host that is away sends no report that could end its turn.
		if len(o.queue) > 0 && o.queue[0] == v.ID && !v.Online && time.Since(o.turn) > turnWithin {
			o.stop(v.ID, "no contact with it")
		}
		if i := slices.Index(o.queue, v.ID); i == 0 {
			v.Update = UpdateRunning
			return
		} else if i > 0 {
			v.Update = UpdateWaiting
			return
		}
		if problem := o.failed[v.ID]; problem != "" && behind(v.Version) {
			v.Update, v.UpdateProblem = UpdateFailed, problem
			return
		}
	}
	if !behind(v.Version) {
		return
	}
	v.Update = UpdateImage
	if st := s.state[v.ID]; st != nil && st.report != nil && st.online() && s.hands(st.report) {
		v.Update = UpdateReady
	}
}

func behind(version string) bool {
	theirs, err1 := release.ParseVersion(version)
	own, err2 := release.ParseVersion(release.Current)
	return err1 == nil && err2 == nil && theirs.Compare(own) < 0
}

// binary hands out one file of the running version.
func (s *Service) binary(w http.ResponseWriter, r *http.Request, _ *store.Host) {
	if r.PathValue("version") != release.Current || s.BinDir == "" {
		http.Error(w, "this version is not here", http.StatusNotFound)
		return
	}
	f, err := update.Open(s.BinDir, release.Current, r.PathValue("file"))
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "this version is not here", http.StatusNotFound)
		return
	} else if err != nil {
		failed(w, "read an installed version", err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = io.Copy(w, f) // the host notices a file that is cut off
}
