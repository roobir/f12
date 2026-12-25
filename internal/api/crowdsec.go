package api

// CrowdSec: its key, a test of the connection, and how it is doing.

import (
	"errors"
	"net/http"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/store"
)

// crowdSecView is the answer for the CrowdSec page.
type crowdSecView struct {
	crowdsec.Status
	KeyStored bool `json:"keyStored"` // for the address in the draft
}

func (s *Server) crowdSecRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/crowdsec", auth.RoleOperator, func(r *http.Request) (any, error) {
		out := crowdSecView{Status: s.CrowdSec.Status()}
		draft, err := s.Store.Draft(r.Context())
		if err != nil || draft.Settings.CrowdSec == nil {
			return out, err
		}
		out.KeyStored, err = s.Store.HasCrowdSecKey(r.Context(), draft.Settings.CrowdSec.URL)
		return out, err
	})
	s.change(mux, "PUT /api/v1/crowdsec/key", auth.RoleAdmin, "changed CrowdSec key", func(r *http.Request) (string, any, error) {
		var in struct{ URL, Key string }
		if err := decode(r, &in); err != nil {
			return "", nil, err
		}
		if in.Key == "" {
			return "", nil, httpError{http.StatusUnprocessableEntity, "enter the key"}
		}
		draft, err := s.Store.Draft(r.Context())
		if err != nil {
			return "", nil, err
		}
		if c := draft.Settings.CrowdSec; c == nil || c.URL != in.URL {
			return "", nil, httpError{http.StatusConflict, "save the address of CrowdSec first"}
		}
		if err := s.Store.SetCrowdSecKey(r.Context(), in.URL, in.Key); err != nil {
			return "", nil, err
		}
		s.CrowdSec.Wake()
		return in.URL, nil, nil
	})
	// Only for administrators, as it makes F12 connect to an address of their choice.
	s.change(mux, "POST /api/v1/crowdsec/check", auth.RoleAdmin, "tested CrowdSec connection", s.checkCrowdSec)
}

func (s *Server) checkCrowdSec(r *http.Request) (string, any, error) {
	var in struct{ URL, CAPEM, Key string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if in.Key == "" {
		key, err := s.Store.CrowdSecKey(r.Context(), in.URL)
		if errors.Is(err, store.ErrNotFound) {
			return "", nil, httpError{http.StatusUnprocessableEntity, "enter the key for this address"}
		} else if err != nil {
			return "", nil, err
		}
		in.Key = string(key)
	}
	if err := crowdsec.Check(r.Context(), crowdsec.Server(in)); err != nil {
		return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	return in.URL, nil, nil
}
