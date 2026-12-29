package api

// The firewall rules: which ones protect, which ones are on trial, and where new ones come from.

import (
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
)

func (s *Server) ruleRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/rules", auth.RoleReader, func(r *http.Request) (any, error) { return s.Rules.Status(r.Context()) })
	s.read(mux, "GET /api/v1/apps", auth.RoleReader, func(*http.Request) (any, error) { return model.BuiltInApps(), nil })
	s.read(mux, "GET /api/v1/rules/offer", auth.RoleOperator, func(r *http.Request) (any, error) {
		offer, err := s.Rules.Check(r.Context())
		if err != nil {
			return nil, httpError{http.StatusBadGateway, err.Error()}
		}
		return offer, nil
	})
	s.change(mux, "POST /api/v1/rules/offer/{version}", auth.RoleAdmin, "started trial of new firewall rules", func(r *http.Request) (string, any, error) {
		return r.PathValue("version"), nil, s.Rules.Fetch(r.Context(), r.PathValue("version"))
	})
	s.change(mux, "POST /api/v1/rules/file", auth.RoleAdmin, "started trial of uploaded firewall rules", s.uploadRules)
	s.change(mux, "POST /api/v1/rules/pack/{version}/trial", auth.RoleAdmin, "started trial of firewall rules", func(r *http.Request) (string, any, error) {
		return r.PathValue("version"), nil, s.Rules.Stage(r.Context(), r.PathValue("version"))
	})
	s.change(mux, "POST /api/v1/rules/pack/{version}/use", auth.RoleAdmin, "changed firewall rules", s.useRules)
	s.change(mux, "PUT /api/v1/rules/trial/accepted", auth.RoleAdmin, "accepted lost exceptions", s.acceptRules)
	s.change(mux, "DELETE /api/v1/rules/trial", auth.RoleAdmin, "ended trial of firewall rules", func(r *http.Request) (string, any, error) {
		return "", nil, s.Rules.Discard(r.Context())
	})
}

func (s *Server) uploadRules(r *http.Request) (string, any, error) {
	var in struct {
		Data []byte `json:"data"`
	}
	if err := decodeUpTo(r, &in, 2*rulepack.MaxArchive); err != nil { // base64 takes a third more
		return "", nil, err
	}
	version, err := s.Rules.Add(r.Context(), in.Data)
	return version, nil, err
}

// goneRules are rules with exceptions that the administrator knows will stop working.
type goneRules struct {
	Gone []int `json:"gone"`
}

func (s *Server) useRules(r *http.Request) (string, any, error) {
	var in goneRules
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	return r.PathValue("version"), nil, s.Rules.Enforce(r.Context(), r.PathValue("version"), in.Gone)
}

func (s *Server) acceptRules(r *http.Request) (string, any, error) {
	var in goneRules
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	return "", nil, s.Rules.Accept(r.Context(), in.Gone)
}
