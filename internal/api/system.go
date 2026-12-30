package api

// Status, live figures and the audit log.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/update"
)

const auditLength = 500

// Status is the answer to "is everything all right?".
type Status struct {
	Snapshot *store.Snapshot `json:"snapshot"` // without its configuration
	Problem  string          `json:"problem,omitempty"`
	EngineUp bool            `json:"engineUp"`
	Version  string          `json:"version"`
	// Engine names the versions of Envoy and the attack filter that this version of F12 belongs to.
	Engine   string           `json:"engine"`
	Launcher *launcher.Status `json:"launcher,omitempty"`
	// LocalEngine is false on a control host that leaves all traffic to others.
	LocalEngine bool `json:"localEngine"`
	// AttackFilter is false where F12 runs without the rules, as in development.
	AttackFilter bool `json:"attackFilter"`
	// HostsDown names hosts that are away; HostsFailed those whose proxy is down or refused its settings.
	HostsDown   []string `json:"hostsDown,omitempty"`
	HostsFailed []string `json:"hostsFailed,omitempty"`
	// CrowdSecProblem is why there is no news about addresses to block, once that lasts.
	CrowdSecProblem string `json:"crowdSecProblem,omitempty"`
	// Offer is what the last look for new versions found, if there was one since the start.
	Offer *update.Offer `json:"offer,omitempty"`
	// LooksForUpdates says that F12 looks once a day.
	LooksForUpdates bool `json:"looksForUpdates"`
}

func (s *Server) systemRoutes(mux *http.ServeMux) {
	s.updateRoutes(mux)
	s.read(mux, "GET /api/v1/status", auth.RoleReader, s.status)
	mux.Handle("GET /api/v1/live", s.signedIn(auth.RoleReader, s.stream))
	s.read(mux, "GET /api/v1/audit", auth.RoleAuditor, func(r *http.Request) (any, error) { return s.Store.AuditLog(r.Context(), auditLength) })
	s.change(mux, "POST /api/v1/engine/restart", auth.RoleAdmin, "restarted engine", func(r *http.Request) (string, any, error) {
		return "", nil, s.withLauncher(func(c *launcher.Client) error { return c.RestartEngine(r.Context()) })
	})
}

func (s *Server) status(r *http.Request) (any, error) {
	active, problem := s.Control.Active()
	head := *active
	head.Config = nil
	out := Status{Snapshot: &head, Problem: problem, EngineUp: s.EngineUp(r.Context()), Version: release.Current, Engine: release.Engine, LocalEngine: s.LocalEngine, AttackFilter: s.Control.CanFilter()}
	if s.Updater != nil {
		out.Offer = s.Updater.Latest()
	}
	var err error
	if out.LooksForUpdates, err = s.Store.LooksForUpdates(r.Context()); err != nil {
		return nil, err
	}
	if c := s.CrowdSec.Status(); c.Alert {
		out.CrowdSecProblem = c.Problem
	}
	others, err := s.Hosts.List(r.Context())
	if err != nil {
		return nil, err
	}
	for _, h := range others {
		if !h.Online {
			out.HostsDown = append(out.HostsDown, h.Name)
		} else if !h.EngineUp || h.State == hosts.Rejected {
			out.HostsFailed = append(out.HostsFailed, h.Name)
		}
	}
	if s.Launcher != nil {
		l, err := s.Launcher.Status(r.Context())
		if err != nil {
			return nil, err
		}
		if s.UpdatesOff != "" {
			l.UpdatesOff = s.UpdatesOff
		}
		out.Launcher = l
	}
	return out, nil
}

// stream sends live figures as server-sent events until the browser leaves or the session ends.
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	out := http.NewResponseController(w)
	samples, stop := s.Live.Subscribe()
	defer stop()
	if raw, err := json.Marshal(s.Live.Past()); err != nil {
		return
	} else if _, err = fmt.Fprintf(w, "event: past\ndata: %s\n\n", raw); err != nil {
		return
	}
	recheck := time.NewTicker(time.Minute)
	defer recheck.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-recheck.C:
			if _, err := s.sessionUser(r); err != nil {
				return
			}
		case sample, open := <-samples:
			if !open {
				return
			}
			raw, err := json.Marshal(sample)
			if err != nil {
				return
			}
			_, err = fmt.Fprintf(w, "data: %s\n\n", raw)
			if errors.Join(err, out.Flush()) != nil {
				return
			}
		}
	}
}
