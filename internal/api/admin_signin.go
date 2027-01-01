package api

// Signing in to F12 itself with a provider: its settings. The sign-in is in admin_flow.go.

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/oidc"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) adminSignInRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/session/provider", s.signInChoice)
	mux.HandleFunc("GET "+startPath, s.startAtProvider)
	mux.HandleFunc("GET "+callbackPath, s.backFromProvider)
	s.read(mux, "GET /api/v1/admin-sign-in", auth.RoleAdmin, func(r *http.Request) (any, error) {
		a, err := s.Store.AdminSignIn(r.Context())
		if errors.Is(err, store.ErrNotFound) {
			return adminSignInView{}, nil
		} else if err != nil {
			return nil, err
		}
		return adminSignInView{On: true, ProviderID: a.Provider.ID, Provider: a.Provider.Name, Issuer: a.Provider.Issuer, Address: a.Address, Roles: a.Roles}, nil
	})
	s.change(mux, "PUT /api/v1/admin-sign-in", auth.RoleAdmin, "changed how administrators sign in", s.setAdminSignIn)
	s.change(mux, "DELETE /api/v1/admin-sign-in", auth.RoleAdmin, "turned off sign-in with a provider", func(r *http.Request) (string, any, error) {
		return "", nil, s.Store.DropAdminSignIn(r.Context())
	})
}

type adminSignInView struct {
	On         bool                `json:"on"`
	ProviderID string              `json:"providerId,omitempty"`
	Provider   string              `json:"provider,omitempty"`
	Issuer     string              `json:"issuer,omitempty"`
	Address    string              `json:"address,omitempty"`
	Roles      map[string][]string `json:"roles,omitempty"`
}

// seenProvider is what the form showed of a provider. A script need not send it.
type seenProvider struct{ Issuer, ClientID, GroupsClaim, CAPEM string }

func (s *Server) setAdminSignIn(r *http.Request) (string, any, error) {
	var in struct {
		ProviderID, Address string
		Roles               map[string][]string
		Seen                *seenProvider
	}
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	address, err := ownAddress(in.Address)
	if err != nil {
		return "", nil, err
	}
	if err := checkRoles(in.Roles); err != nil {
		return "", nil, err
	}
	draft, err := s.Store.Draft(r.Context())
	if err != nil {
		return "", nil, err
	}
	i := slices.IndexFunc(draft.Identity, func(p model.IdentityProvider) bool { return p.ID == in.ProviderID })
	if i < 0 {
		return "", nil, httpError{http.StatusUnprocessableEntity, "choose a sign-in provider"}
	}
	// An operator may have edited the provider. Its addresses are looked up again, and the form shows the rest that decides who gets in.
	p := draft.Identity[i]
	if in.Seen != nil && *in.Seen != (seenProvider{p.Issuer, p.ClientID, p.Groups, p.CAPEM}) {
		return "", nil, httpError{http.StatusConflict, "somebody has just changed this provider; look at it again"}
	}
	found, err := oidc.Discover(r.Context(), p.Issuer, p.CAPEM)
	if err != nil {
		return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	p.Issuer, p.AuthorizationURL, p.TokenURL, p.KeysURL, p.BasicAuth = found.Issuer, found.AuthorizationURL, found.TokenURL, found.KeysURL, found.BasicAuth
	if _, err := s.Store.ClientSecret(r.Context(), p.ID, p.TokenURL); errors.Is(err, store.ErrNotFound) {
		return "", nil, httpError{http.StatusUnprocessableEntity, "enter the client secret at the sign-in provider first"}
	} else if err != nil {
		return "", nil, err
	}
	return p.Issuer, nil, s.Store.SetAdminSignIn(r.Context(), &store.AdminSignIn{Provider: p, Address: address, Roles: in.Roles})
}

// ownAddress reduces what somebody copied from the address bar to scheme, name and port.
func ownAddress(text string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(text))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", httpError{http.StatusUnprocessableEntity, "enter the address of F12, starting with https://"}
	}
	return "https://" + strings.ToLower(u.Host), nil
}

func checkRoles(roles map[string][]string) error {
	any := false
	for role, groups := range roles {
		if err := validRole(role); err != nil {
			return err
		}
		if slices.Contains(groups, "") {
			return httpError{http.StatusUnprocessableEntity, "a group has no name"}
		}
		any = any || len(groups) > 0
	}
	if !any {
		return httpError{http.StatusUnprocessableEntity, "name at least one group; nobody could sign in otherwise"}
	}
	return nil
}

// roleOf returns the most powerful role that one of the groups gives, or nothing.
func roleOf(roles map[string][]string, groups []string) string {
	for _, role := range []string{auth.RoleAdmin, auth.RoleOperator, auth.RoleAuditor, auth.RoleReader} {
		if slices.ContainsFunc(roles[role], func(g string) bool { return slices.Contains(groups, g) }) {
			return role
		}
	}
	return ""
}
