package api

// Signing in with a name and a password.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) publicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/setup", func(w http.ResponseWriter, r *http.Request) {
		done, err := s.Store.HasUsers(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, map[string]bool{"needed": !done})
	})
	mux.HandleFunc("POST /api/v1/setup", s.firstRun)
	mux.HandleFunc("POST /api/v1/session", s.signIn)
	mux.HandleFunc("DELETE /api/v1/session", s.signOut)
	s.read(mux, "GET /api/v1/me", auth.RoleReader, func(r *http.Request) (any, error) { return currentUser(r), nil })
	s.change(mux, "PUT /api/v1/me/view", auth.RoleReader, "changed view", s.setView)
	s.change(mux, "PUT /api/v1/me/password", auth.RoleReader, "changed own password", s.setPassword)
}

func userName(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// attempt counts one try at something that can be guessed, or refuses it for now. A successful
// caller clears the count.
func (s *Server) attempt(keys ...string) error {
	if wait := s.attempts.Attempt(keys...); wait > 0 {
		return httpError{http.StatusTooManyRequests, fmt.Sprintf("too many attempts; try again in %d seconds", int(math.Ceil(wait.Seconds())))}
	}
	return nil
}

// signIn answers a correct password with ErrCodeNeeded if the user has one-time codes. The browser
// then sends everything again with the code, so nothing half signed in has to be remembered.
func (s *Server) signIn(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Password, Code string }
	if err := decode(r, &in); err != nil {
		fail(w, err)
		return
	}
	name := userName(in.Name)
	if !validName.MatchString(name) {
		name = "(no valid name)" // strangers must not fill memory or the audit log with long ones
	}
	s.startSession(w, r, name, in.Password, in.Code)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, name, password, code string) {
	u, how, err := s.identify(r, name, password, code)
	if errors.Is(err, auth.ErrDenied) || errors.Is(err, auth.ErrWrongCode) {
		err = errors.Join(err, s.Store.Audit(context.WithoutCancel(r.Context()), name, clientIP(r), "failed to sign in", how))
	}
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.welcome(w, r, u, how); err != nil {
		fail(w, err)
		return
	}
	reply(w, u)
}

// welcome gives the browser of a user a session.
func (s *Server) welcome(w http.ResponseWriter, r *http.Request, u *store.User, how string) error {
	token, life, err := auth.StartSession(r.Context(), s.Store, u)
	if err != nil {
		return err
	}
	if err := s.Store.Audit(r.Context(), u.Name, clientIP(r), "signed in", how); err != nil {
		return err
	}
	setCookie(w, token, int(life.Seconds()))
	return nil
}

// identify checks who is signing in. how is a remark for the audit log.
func (s *Server) identify(r *http.Request, name, password, code string) (u *store.User, how string, err error) {
	keys := []string{"ip " + clientIP(r), "name " + name}
	if err := s.attempt(keys...); err != nil {
		return nil, "", err
	}
	if u, err = auth.CheckUser(r.Context(), s.Store, name, password); err != nil {
		s.attempts.Failed(keys...)
		return nil, "", err
	}
	s.attempts.Succeeded(keys...)
	if !u.SecondFactor {
		return u, "", nil
	}
	if code == "" {
		return nil, "", auth.ErrCodeNeeded
	}
	recovery, err := s.useCode(r, u, code)
	if err != nil {
		return nil, "correct password, wrong code", err
	}
	if recovery {
		how = "with a recovery code"
	}
	return u, how, nil
}
