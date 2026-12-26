package api

// First-run setup and the signed-in user's own settings.

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

// Setup guards the first-run page. Whoever can read the container log owns the machine, so the
// token there proves the right to create the first administrator. Done is called once there is one.
type Setup struct {
	Token string
	Done  func()
}

func (s *Server) firstRun(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token, Name, Password, View string }
	if err := errors.Join(s.attempt("setup"), decode(r, &in)); err != nil {
		fail(w, err)
		return
	}
	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.Token)), []byte(s.Setup.Token)) != 1 {
		fail(w, httpError{http.StatusUnauthorized, "the setup code is not correct; run f12 setup-code to see it"})
		return
	}
	s.attempts.Succeeded("setup")
	name := userName(in.Name)
	if err := errors.Join(nameProblem(name), validView(in.View), passwordProblem(in.Password)); err != nil {
		fail(w, err)
		return
	}
	u := store.User{ID: uuid.NewString(), Name: name, Password: auth.Hash(in.Password), Role: auth.RoleAdmin, View: in.View}
	if err := s.Store.CreateFirstUser(r.Context(), u); errors.Is(err, store.ErrConflict) {
		fail(w, httpError{http.StatusConflict, "F12 is already set up; sign in instead"})
		return
	} else if err != nil {
		fail(w, err)
		return
	}
	s.Setup.Done()
	s.startSession(w, r, name, in.Password, "")
}

func validView(v string) error {
	if !slices.Contains([]string{"quick", "enterprise"}, v) {
		return httpError{http.StatusBadRequest, "the view must be quick or enterprise"}
	}
	return nil
}

func passwordProblem(p string) error {
	if err := auth.CheckPassword(p); err != nil {
		return httpError{http.StatusBadRequest, err.Error()}
	}
	return nil
}

func (s *Server) setView(r *http.Request) (string, any, error) {
	var in struct{ View string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if err := validView(in.View); err != nil {
		return "", nil, err
	}
	return in.View, nil, s.Store.SetView(r.Context(), currentUser(r).ID, in.View)
}

func (s *Server) setPassword(r *http.Request) (string, any, error) {
	var in struct{ Current, New string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	u := currentUser(r)
	if err := s.confirmPassword(u, in.Current); err != nil {
		return "", nil, err
	}
	if err := passwordProblem(in.New); err != nil {
		return "", nil, err
	}
	if in.New == in.Current {
		return "", nil, httpError{http.StatusBadRequest, "the new password must differ from the current one"}
	}
	// Ends every session of this user, including one that may have been stolen.
	return "", nil, s.Store.SetPassword(r.Context(), u.ID, auth.Hash(in.New), 0)
}
