package api

// The way to the sign-in provider and back. The browser keeps what belongs to it in a cookie, so that
// strangers who start signing in take no memory here.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/roobir/f12/internal/oidc"
	"github.com/roobir/f12/internal/store"
)

const (
	startPath    = "/api/v1/session/start"
	callbackPath = "/api/v1/session/callback"
	flowCookie   = "__Host-f12-flow"
	flowSeconds  = 600
)

// Reasons that the sign-in page explains. The audit log has the details.
const (
	reasonFailed = "failed"
	reasonGroups = "groups"
	reasonName   = "name"
	reasonWait   = "wait"
)

// signInChoice tells the sign-in page about the provider, if there is one.
func (s *Server) signInChoice(w http.ResponseWriter, r *http.Request) {
	a, err := s.Store.AdminSignIn(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		reply(w, map[string]string{})
		return
	} else if err != nil {
		fail(w, err)
		return
	}
	// The whole address: the browser must come back to where its cookie is.
	reply(w, map[string]string{"name": a.Provider.Name, "start": a.Address + startPath})
}

func (s *Server) login(ctx context.Context) (*store.AdminSignIn, oidc.Login, error) {
	a, err := s.Store.AdminSignIn(ctx)
	if err != nil {
		return nil, oidc.Login{}, err
	}
	secret, err := s.Store.ClientSecret(ctx, a.Provider.ID, a.Provider.TokenURL)
	return a, oidc.Login{Provider: a.Provider, Secret: string(secret), Redirect: a.Address + callbackPath}, err
}

func (s *Server) startAtProvider(w http.ResponseWriter, r *http.Request) {
	_, l, err := s.login(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	flow := oidc.NewFlow()
	address, err := l.Address(flow)
	if err != nil {
		fail(w, err)
		return
	}
	raw, err := json.Marshal(flow)
	if err != nil {
		fail(w, err)
		return
	}
	setFlow(w, base64.RawURLEncoding.EncodeToString(raw), flowSeconds)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, address, http.StatusSeeOther)
}

// setFlow uses SameSite=Lax, unlike the session: coming back from the provider is a step from another site.
func setFlow(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: value, Path: "/", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func flowOf(r *http.Request) (f oidc.Flow, err error) {
	c, err := r.Cookie(flowCookie)
	if err != nil {
		return f, errors.New("this browser did not start signing in, or took longer than ten minutes")
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return f, err
	}
	return f, json.Unmarshal(raw, &f)
}

func (s *Server) backFromProvider(w http.ResponseWriter, r *http.Request) {
	setFlow(w, "", -1)
	w.Header().Set("Cache-Control", "no-store")
	reason := s.enter(w, r)
	target := "/"
	if reason != "" {
		target += "?signin=" + reason
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}
