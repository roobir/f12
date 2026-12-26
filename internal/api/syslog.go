package api

// The export to a syslog server. Only administrators see and change where it goes.

import (
	"errors"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/syslog"
)

func (s *Server) syslogRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/syslog", auth.RoleAdmin, func(*http.Request) (any, error) {
		settings, status := s.Syslog.Current()
		return struct {
			Settings syslog.Settings `json:"settings"`
			Status   syslog.Status   `json:"status"`
		}{settings, status}, nil
	})
	s.change(mux, "PUT /api/v1/syslog", auth.RoleAdmin, "changed syslog export", func(r *http.Request) (string, any, error) {
		return s.withSyslog(r, func(in syslog.Settings) error { return s.Syslog.Save(r.Context(), in, s.Control.UseRequests) })
	})
	s.change(mux, "POST /api/v1/syslog/test", auth.RoleAdmin, "sent syslog test message", func(r *http.Request) (string, any, error) {
		return s.withSyslog(r, func(in syslog.Settings) error {
			err := s.Syslog.Test(r.Context(), in)
			if err != nil && !errors.As(err, new(syslog.ErrSettings)) {
				return httpError{http.StatusBadGateway, "the server cannot be reached: " + err.Error()}
			}
			return err
		})
	})
}

func (s *Server) withSyslog(r *http.Request, do func(syslog.Settings) error) (string, any, error) {
	var in syslog.Settings
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	err := do(in)
	if wrong := syslog.ErrSettings(""); errors.As(err, &wrong) {
		return "", nil, httpError{http.StatusUnprocessableEntity, wrong.Error()}
	}
	if !in.Enabled {
		return "off", nil, err
	}
	return in.Protocol + " to " + in.Host, nil, err
}
