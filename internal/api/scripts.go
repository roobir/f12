package api

// Trying a script on an example, before it meets real traffic.

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/plugins/script"
)

// maxExample is the number of headers in an example.
const maxExample = 50

func (s *Server) scriptRoutes(mux *http.ServeMux) {
	s.read(mux, "POST /api/v1/scripts/try", auth.RoleOperator, s.tryScript)
}

func (s *Server) tryScript(r *http.Request) (any, error) {
	var in struct {
		Name, Source      string
		Request, Response []script.Header
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if len(in.Request) > maxExample || len(in.Response) > maxExample {
		return nil, httpError{http.StatusUnprocessableEntity, "the example has too many headers"}
	}
	program := script.Try(script.Source{Name: in.Name, Text: in.Source}, in.Request, in.Response)
	message, err := engine.TryLua(r.Context(), s.Envoy, s.RunDir, program)
	if errors.Is(err, engine.ErrCannotTry) {
		slog.Warn("could not try a script", "err", err)
		return nil, httpError{http.StatusServiceUnavailable, engine.ErrCannotTry.Error()}
	}
	return script.Read(message), err
}
