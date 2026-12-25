package api

// The cookie of a session, and the user it belongs to.

import (
	"errors"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

// cookieName uses the __Host- prefix: browsers then insist on Secure, Path=/ and no Domain.
const cookieName = "__Host-f12"

func setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (s *Server) sessionUser(r *http.Request) (*store.User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, httpError{http.StatusUnauthorized, "sign in first"}
	}
	u, err := s.Store.SessionUser(r.Context(), auth.TokenHash(c.Value))
	if errors.Is(err, store.ErrNotFound) {
		return nil, httpError{http.StatusUnauthorized, "your session has ended; sign in again"}
	}
	return u, err
}

// sessionHash identifies the session of a signed-in request in the database.
func sessionHash(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "" // cannot happen behind signedIn
	}
	return auth.TokenHash(c.Value)
}

func (s *Server) signOut(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.Store.DeleteSession(r.Context(), auth.TokenHash(c.Value)); err != nil {
			fail(w, err)
			return
		}
	}
	setCookie(w, "", -1)
	reply(w, nil)
}
