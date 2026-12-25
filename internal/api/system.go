package api

// Status, live figures, versions and updates, and the audit log.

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
)

const auditLength = 500

// Status is the answer to "is everything all right?".
type Status struct {
	Snapshot *store.Snapshot  `json:"snapshot"` // without its configuration
	Problem  string           `json:"problem,omitempty"`
	EngineUp bool             `json:"engineUp"`
	Version  string           `json:"version"`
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
}

func (s *Server) systemRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/status", auth.RoleReader, s.status)
	mux.Handle("GET /api/v1/live", s.signedIn(auth.RoleReader, s.stream))
	s.read(mux, "GET /api/v1/audit", auth.RoleAuditor, func(r *http.Request) (any, error) { return s.Store.AuditLog(r.Context(), auditLength) })
	s.read(mux, "GET /api/v1/update", auth.RoleOperator, func(r *http.Request) (any, error) {
		offer, err := s.Updater.Check(r.Context())
		if err != nil {
			return nil, httpError{http.StatusBadGateway, err.Error()}
		}
		return offer, nil
	})
	s.change(mux, "POST /api/v1/update/{version}", auth.RoleAdmin, "installed update", s.install)
	s.change(mux, "DELETE /api/v1/update/alert", auth.RoleOperator, "dismissed update alert", func(r *http.Request) (string, any, error) {
		return "", nil, s.withLauncher(func(c *launcher.Client) error { return c.DismissAlert(r.Context()) })
	})
	s.change(mux, "POST /api/v1/engine/restart", auth.RoleAdmin, "restarted engine", func(r *http.Request) (string, any, error) {
		return "", nil, s.withLauncher(func(c *launcher.Client) error { return c.RestartEngine(r.Context()) })
	})
}

func (s *Server) withLauncher(do func(*launcher.Client) error) error {
	if s.Launcher == nil {
		return httpError{http.StatusConflict, "F12 was started without its launcher"}
	}
	if err := do(s.Launcher); err != nil {
		return httpError{http.StatusConflict, err.Error()}
	}
	return nil
}

func (s *Server) status(r *http.Request) (any, error) {
	active, problem := s.Control.Active()
	head := *active
	head.Config = nil
	out := Status{Snapshot: &head, Problem: problem, EngineUp: s.EngineUp(r.Context()), Version: release.Current, LocalEngine: s.LocalEngine, AttackFilter: s.Control.CanFilter()}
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

func (s *Server) install(r *http.Request) (string, any, error) {
	v := r.PathValue("version")
	if s.UpdatesOff != "" {
		return v, nil, httpError{http.StatusConflict, "updates are off: " + s.UpdatesOff}
	}
	return v, nil, s.withLauncher(func(*launcher.Client) error { return s.Updater.Install(r.Context(), v) })
}

// stream sends live figures as server-sent events until the browser leaves or the session ends.
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	out := http.NewResponseController(w)
	samples, stop := s.Live.Subscribe()
	defer stop()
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
