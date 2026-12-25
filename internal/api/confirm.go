package api

// Asking again who is there, before an action of consequence.

import (
	"errors"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

// confirmPassword makes sure that the person at the browser is the one who signed in.
func (s *Server) confirmPassword(u *store.User, password string) error {
	if u.External {
		return httpError{http.StatusForbidden, "this needs an administrator who signs in to F12 with a password"}
	}
	key := "name " + u.Name
	if err := s.attempt(key); err != nil {
		return err
	}
	if !auth.Verify(password, u.Password) {
		s.attempts.Failed(key)
		return httpError{http.StatusForbidden, "the current password is not correct"}
	}
	s.attempts.Succeeded(key)
	return nil
}

// confirmBoth reads and checks the password and a code.
func (s *Server) confirmBoth(r *http.Request) (*store.User, error) {
	var in struct{ Password, Code string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	u := currentUser(r)
	if !u.SecondFactor {
		return nil, httpError{http.StatusConflict, "one-time codes are already off"}
	}
	return u, s.confirm(r, u, in.Password, in.Code)
}

// confirm asks for everything that signing in takes, before an action of consequence.
func (s *Server) confirm(r *http.Request, u *store.User, password, code string) error {
	if err := s.confirmPassword(u, password); err != nil || !u.SecondFactor {
		return err
	}
	_, err := s.useCode(r, u, code)
	if errors.Is(err, auth.ErrWrongCode) {
		return httpError{http.StatusForbidden, err.Error()} // 401 would mean that the session ended
	}
	return err
}

// useCode counts code attempts apart from passwords: only someone who knows the password can make
// the real user wait here.
func (s *Server) useCode(r *http.Request, u *store.User, code string) (recovery bool, err error) {
	key := "code " + u.Name
	if err := s.attempt(key); err != nil {
		return false, err
	}
	recovery, err = auth.UseCode(r.Context(), s.Store, u, code)
	if err == nil {
		s.attempts.Succeeded(key)
	}
	return recovery, err
}
