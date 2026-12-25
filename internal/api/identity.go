package api

// Where visitors of the sites sign in. The providers themselves are part of the draft.

import (
	"net/http"
	"slices"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/oidc"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) identityRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/identity/secrets", auth.RoleOperator, func(r *http.Request) (any, error) { return s.Store.ClientSecrets(r.Context()) })
	s.change(mux, "PUT /api/v1/identity/secrets", auth.RoleAdmin, "changed client secret", s.setClientSecret)
	// Only for administrators, as it makes F12 connect to an address of their choice.
	s.change(mux, "POST /api/v1/identity/lookup", auth.RoleAdmin, "looked up identity provider", func(r *http.Request) (string, any, error) {
		var in struct{ Issuer, CAPEM string }
		if err := decode(r, &in); err != nil {
			return "", nil, err
		}
		found, err := oidc.Discover(r.Context(), in.Issuer, in.CAPEM)
		if err != nil {
			return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
		}
		return found.Issuer, found, nil
	})
}

func (s *Server) setClientSecret(r *http.Request) (string, any, error) {
	var in store.ClientSecret
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if in.Secret == "" {
		return "", nil, httpError{http.StatusUnprocessableEntity, "enter the client secret"}
	}
	draft, err := s.Store.Draft(r.Context())
	if err != nil {
		return "", nil, err
	}
	i := slices.IndexFunc(draft.Identity, func(p model.IdentityProvider) bool { return p.ID == in.Provider && p.TokenURL == in.TokenURL })
	if i < 0 {
		return "", nil, httpError{http.StatusConflict, "save the identity provider first"}
	}
	if err := s.Store.SetClientSecret(r.Context(), in); err != nil {
		return "", nil, err
	}
	return draft.Identity[i].Name, nil, s.refresh(r.Context())
}
