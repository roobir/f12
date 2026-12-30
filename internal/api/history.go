package api

// Figures over time, and how the computers of all hosts are doing now.

import (
	"errors"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/history"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/machine"
)

type machineView struct {
	Host string `json:"host"` // "local" for the control host itself
	machine.Health
}

func (s *Server) historyRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/history", auth.RoleReader, func(r *http.Request) (any, error) {
		q, subject := r.URL.Query(), history.All
		if q.Has("site") {
			subject = history.SiteSubject(q.Get("site"))
		} else if q.Has("host") {
			subject = history.HostSubject(q.Get("host"))
		}
		out, err := history.Range(r.Context(), s.Store, q.Get("range"), subject, time.Now())
		if errors.Is(err, history.ErrNoRange) {
			return nil, httpError{http.StatusBadRequest, err.Error()}
		}
		return out, err
	})
	s.read(mux, "GET /api/v1/machines", auth.RoleReader, func(*http.Request) (any, error) { return s.machines(), nil })
}

// machines lists the control host first, and then the others by name.
func (s *Server) machines() []machineView {
	out, others := []machineView{{hosts.Local, s.Watch.Machine.Health()}}, s.Hosts.Machines()
	for _, name := range slices.Sorted(maps.Keys(others)) {
		out = append(out, machineView{name, others[name]})
	}
	return out
}
