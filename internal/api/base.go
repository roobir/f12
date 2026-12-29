package api

// The systems below F12: what can be updated there, and how it goes.

import (
	"context"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/hosts"
)

type hostBase struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Local  bool   `json:"local"`
	Online bool   `json:"online"`
	// Shares says that another host can take over the address of this one while it restarts.
	Shares bool `json:"shares"`
	// Status is missing where F12 cannot update the system: a container image brings it there, or the helper is missing.
	Status *base.Status `json:"status,omitempty"`
}

func (s *Server) baseRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/base", auth.RoleOperator, func(r *http.Request) (any, error) {
		_, _, shared := s.Machine.Report(r.Context())
		out := []hostBase{{ID: hosts.Local, Local: true, Online: true, Shares: shared != nil, Status: s.Base.Status(r.Context())}}
		others, err := s.Hosts.List(r.Context())
		for _, h := range others {
			out = append(out, hostBase{ID: h.ID, Name: h.Name, Online: h.Online, Shares: h.Shared != nil, Status: h.Base})
		}
		return out, err
	})
	s.change(mux, "POST /api/v1/base/{host}/{command}", auth.RoleAdmin, "changed the system of a host", func(r *http.Request) (string, any, error) {
		id, command := r.PathValue("host"), r.PathValue("command")
		if !base.Known(command) {
			return "", nil, httpError{http.StatusBadRequest, "unknown command"}
		}
		name, err := s.tend(r.Context(), id, command)
		if err != nil {
			return "", nil, httpError{http.StatusConflict, err.Error()}
		}
		return name + ": " + command, nil, nil
	})
}

func (s *Server) tend(ctx context.Context, id, command string) (name string, err error) {
	if id == hosts.Local {
		return "this host", s.Base.Do(ctx, command)
	}
	return s.Hosts.Tend(id, command)
}
