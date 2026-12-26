package api

// How F12 itself is doing, and the event log.

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/store"
)

const eventsPage = 100

type healthView struct {
	machine.Health
	// SaveProblem is why settings cannot be stored; empty if they can.
	SaveProblem string `json:"saveProblem,omitempty"`
	Database    string `json:"database"` // sqlite or postgres
	// Problems are the events that go on.
	Problems []store.Incident `json:"problems"`
}

func (s *Server) healthRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/health", auth.RoleReader, func(r *http.Request) (any, error) {
		v := healthView{Health: s.Watch.Machine.Health(), Database: s.Store.Engine(), Problems: s.Watch.Current(r.Context())}
		if err := s.Watch.Saving(); err != nil {
			v.SaveProblem = err.Error()
		}
		return v, nil
	})
	s.read(mux, "GET /api/v1/events", auth.RoleReader, func(r *http.Request) (any, error) {
		q := r.URL.Query()
		f := store.IncidentFilter{Group: q.Get("group"), Limit: eventsPage}
		if v := q.Get("before"); v != "" {
			var err error
			if f.Before, err = strconv.ParseInt(v, 10, 64); err != nil {
				return nil, httpError{http.StatusBadRequest, "before must be the number of an event"}
			}
		}
		if v := q.Get("news"); v != "" {
			news, err := strconv.ParseBool(v)
			if err != nil {
				return nil, httpError{http.StatusBadRequest, "news must be true or false"}
			}
			f.News = &news
		}
		out, err := s.Store.FindIncidents(r.Context(), f)
		if errors.Is(err, store.ErrNoGroup) {
			return nil, httpError{http.StatusBadRequest, err.Error()}
		}
		return out, err
	})
}
