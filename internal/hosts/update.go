package hosts

// Giving the other hosts the version of F12 that this one installed. They check its signature themselves and
// take turns: the next one starts when the one before has run it for a while.

import (
	"errors"
	"runtime"
	"slices"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/update"
)

// How a host gets a newer version.
const (
	UpdateReady   = "ready"   // from here, when somebody asks for it
	UpdateWaiting = "waiting" // for its turn
	UpdateRunning = "running"
	UpdateFailed  = "failed"
	UpdateImage   = "image" // only with a new container image
)

// HostUpdateFailed is a code of the event log.
const HostUpdateFailed = "HOST_UPDATE_FAILED"

const (
	proven     = 30 * time.Second // how long a host runs a version before the next one gets it
	turnWithin = 20 * time.Minute // a download over a slow line takes a while
)

// ErrNoUpdate means that a host cannot get its version from here.
var ErrNoUpdate = errors.New("this host cannot take this version from the control host")

// rollout is a version on its way to the other hosts.
type rollout struct {
	version string
	queue   []string  // IDs; the first one has its turn
	turn    time.Time // since when it is the turn of the first one
	asked   bool      // that host was
	started int64     // when F12 started there, before it was asked
	good    time.Time // since when it runs the version
	failed  map[string]string
}

func (r *rollout) next() {
	r.queue, r.turn, r.asked, r.good = r.queue[1:], time.Now(), false, time.Time{}
}

// stop ends it: the hosts after this one would most likely fail the same way.
func (r *rollout) stop(id, problem string) {
	r.failed[id], r.queue, r.asked, r.good = problem, nil, false, time.Time{}
}

// leave takes out a host that was removed, or those behind it would wait for ever.
func (r *rollout) leave(id string) {
	if r == nil {
		return
	}
	if i := slices.Index(r.queue, id); i == 0 {
		r.next()
	} else if i > 0 {
		r.queue = slices.Delete(r.queue, i, i+1)
	}
}

// UpdateHosts gives this version to hosts, one after the other. More can be added while others wait.
func (s *Service) UpdateHosts(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		st := s.state[id]
		if st == nil || st.report == nil || !st.online() || !s.hands(st.report) {
			return ErrNoUpdate
		}
	}
	if s.rollout == nil || s.rollout.version != release.Current {
		s.rollout = &rollout{version: release.Current, failed: map[string]string{}}
	}
	if len(s.rollout.queue) == 0 {
		s.rollout.turn = time.Now()
	}
	for _, id := range ids {
		delete(s.rollout.failed, id)
		if !slices.Contains(s.rollout.queue, id) {
			s.rollout.queue = append(s.rollout.queue, id)
		}
	}
	return nil
}

// hands reports whether a host can take the running version from here.
func (s *Service) hands(r *link.Report) bool {
	if r.Updates == nil || r.Updates.Platform != runtime.GOOS+"/"+runtime.GOARCH || r.Engine != release.Engine || !behind(r.Version) || s.BinDir == "" {
		return false
	}
	f, err := update.Open(s.BinDir, release.Current, update.Binary) // missing if this version came with the image
	if err != nil {
		return false
	}
	return f.Close() == nil
}

// turn looks at a report. It returns a version if this host should install it now, and an entry for the event
// log if that did not work. The caller holds s.mu.
func (s *Service) turn(h *store.Host, r *link.Report) (version string, ended *store.Incident) {
	o := s.rollout
	if o == nil || len(o.queue) == 0 || o.queue[0] != h.ID {
		return "", nil
	}
	if !o.asked {
		o.asked, o.started = true, r.Started
	}
	if r.Version == o.version {
		if o.good.IsZero() {
			o.good = time.Now()
		}
		if time.Since(o.good) >= proven && r.EngineUp {
			o.next()
		}
		return "", nil
	}
	var problem string
	switch u := r.Updates; {
	case u == nil:
		problem = "it does not take versions from here any more"
	case u.Tried == o.version && u.Problem != "":
		problem = u.Problem
	case r.Started != o.started || !o.good.IsZero():
		problem = "it started with the old version again"
		if u.Undone != "" {
			problem += ": " + u.Undone
		}
	case time.Since(o.turn) > turnWithin:
		problem = "it took too long"
	default:
		return o.version, nil
	}
	o.stop(h.ID, problem)
	return "", &store.Incident{Code: HostUpdateFailed, Kind: "hosts", Object: h.ID, Name: h.Name,
		Message: h.Name + " did not get F12 " + o.version + ", so the hosts after it keep their version too: " + problem + "."}
}
