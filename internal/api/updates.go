package api

// New versions of F12 itself.

import (
	"context"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/launcher"
)

func (s *Server) updateRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/update", auth.RoleOperator, func(r *http.Request) (any, error) {
		offer, err := s.Updater.Check(r.Context(), r.URL.Query().Has("again"))
		if err != nil {
			return nil, httpError{http.StatusBadGateway, err.Error()}
		}
		return offer, nil
	})
	s.change(mux, "POST /api/v1/update/{version}", auth.RoleAdmin, "installed update", s.install)
	s.change(mux, "PUT /api/v1/update/look", auth.RoleAdmin, "changed the daily look for updates", func(r *http.Request) (string, any, error) {
		var in struct{ On bool }
		if err := decode(r, &in); err != nil {
			return "", nil, err
		}
		return map[bool]string{true: "on", false: "off"}[in.On], nil, s.Store.SetLooksForUpdates(r.Context(), in.On)
	})
	s.change(mux, "DELETE /api/v1/update/alert", auth.RoleOperator, "dismissed update alert", func(r *http.Request) (string, any, error) {
		return "", nil, s.withLauncher(func(c *launcher.Client) error { return c.DismissAlert(r.Context()) })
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

func (s *Server) install(r *http.Request) (string, any, error) {
	v := r.PathValue("version")
	if s.UpdatesOff != "" {
		return v, nil, httpError{http.StatusConflict, "updates are off: " + s.UpdatesOff}
	}
	err := s.withLauncher(func(*launcher.Client) error {
		return s.Updater.Install(r.Context(), v, func(ctx context.Context) error { return s.Store.CopyBefore(ctx, v) })
	})
	return v, nil, err
}
