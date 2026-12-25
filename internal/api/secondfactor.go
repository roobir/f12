package api

// One-time codes for the signed-in user. Every change asks for the password again, so an open
// browser is not enough to take over or weaken an account.

import (
	"errors"
	"net"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) secondFactorRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/me/second-factor", auth.RoleReader, s.secondFactor)
	s.change(mux, "POST /api/v1/me/second-factor", auth.RoleReader, "turned on one-time codes", s.enableSecondFactor)
	s.change(mux, "POST /api/v1/me/second-factor/off", auth.RoleReader, "turned off one-time codes", s.disableSecondFactor)
	s.change(mux, "POST /api/v1/me/second-factor/recovery", auth.RoleReader, "made new recovery codes", s.newRecoveryCodes)
	s.change(mux, "DELETE /api/v1/users/{id}/second-factor", auth.RoleAdmin, "turned off one-time codes of", s.disableForOther)
}

type factorState struct {
	On           bool `json:"on"`
	RecoveryLeft int  `json:"recoveryLeft"`
	// Secret and Address set up an app. They are new and random with every request, and mean
	// nothing until the user sends the secret back with a matching code.
	Secret  string `json:"secret,omitempty"`
	Address string `json:"address,omitempty"`
}

type recoveryAnswer struct {
	Recovery []string `json:"recovery"`
}

func (s *Server) secondFactor(r *http.Request) (any, error) {
	u := currentUser(r)
	if u.SecondFactor {
		left, err := s.Store.RecoveryCodesLeft(r.Context(), u.ID)
		return factorState{On: true, RecoveryLeft: left}, err
	}
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host // without a port
	}
	secret, address := auth.NewCodeSecret(u.Name + "@" + host)
	return factorState{Secret: secret, Address: address}, nil
}

func (s *Server) enableSecondFactor(r *http.Request) (string, any, error) {
	var in struct{ Password, Secret, Code string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	u := currentUser(r)
	if err := s.confirmPassword(u, in.Password); err != nil {
		return "", nil, err
	}
	factor, recovery, err := auth.NewSecondFactor(in.Secret, in.Code)
	if err != nil {
		return "", nil, httpError{http.StatusBadRequest, err.Error()}
	}
	err = s.Store.EnableSecondFactor(r.Context(), u.ID, factor, sessionHash(r))
	if errors.Is(err, store.ErrConflict) {
		return "", nil, httpError{http.StatusConflict, "one-time codes are already on; turn them off first to use another app"}
	}
	return "", recoveryAnswer{recovery}, err
}

func (s *Server) disableSecondFactor(r *http.Request) (string, any, error) {
	u, err := s.confirmBoth(r)
	if err != nil {
		return "", nil, err
	}
	return "", nil, s.Store.DisableSecondFactor(r.Context(), u.ID, sessionHash(r))
}

func (s *Server) newRecoveryCodes(r *http.Request) (string, any, error) {
	u, err := s.confirmBoth(r)
	if err != nil {
		return "", nil, err
	}
	codes, hashes := auth.NewRecoveryCodes()
	return "", recoveryAnswer{codes}, s.Store.SetRecoveryCodes(r.Context(), u.ID, hashes)
}

// disableForOther helps someone who lost both the app and the recovery codes. They are signed out
// everywhere, as whoever has the phone may have a session too.
func (s *Server) disableForOther(r *http.Request) (string, any, error) {
	u, err := s.passwordUser(r)
	if err != nil {
		return "", nil, err
	}
	return u.Name, nil, s.Store.DisableSecondFactor(r.Context(), u.ID, "")
}
