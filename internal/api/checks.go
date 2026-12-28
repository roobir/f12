package api

// Trying a health check before it decides about real traffic.

import (
	"net/http"
	"slices"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/probe"
)

func (s *Server) checkRoutes(mux *http.ServeMux) {
	// Everybody who may do this may also publish a check, which asks the same servers all the time.
	s.change(mux, "POST /api/v1/monitors/try", auth.RoleOperator, "tried health check", s.tryCheck)
}

func (s *Server) tryCheck(r *http.Request) (string, any, error) {
	var in struct {
		PoolID  string        `json:"poolId"`
		Monitor model.Monitor `json:"monitor"`
	}
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if problems := in.Monitor.Validate(); len(problems) > 0 {
		return "", nil, problems
	}
	draft, err := s.Store.Draft(r.Context())
	if err != nil {
		return "", nil, err
	}
	i := slices.IndexFunc(draft.Pools, func(p model.Pool) bool { return p.ID == in.PoolID })
	if i < 0 {
		return "", nil, httpError{http.StatusNotFound, "this pool no longer exists"}
	}
	return draft.Pools[i].Name, probe.Pool(r.Context(), draft, draft.Pools[i], in.Monitor), nil
}
