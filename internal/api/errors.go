package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/authority"
	"github.com/roobir/f12/internal/bundle"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

// httpError is a problem the caller can act on, with the status to send.
type httpError struct {
	status  int
	message string
}

func (e httpError) Error() string { return e.message }

type errorBody struct {
	Error    string         `json:"error"`
	Problems model.Problems `json:"problems,omitempty"`
	// CodeNeeded tells the sign-in page that the password was right.
	CodeNeeded bool `json:"codeNeeded,omitempty"`
}

// fail translates an error. Unknown ones are logged in full but not shown, as they may hold
// internal details.
func fail(w http.ResponseWriter, err error) {
	status, body := http.StatusInternalServerError, errorBody{Error: "something went wrong; the F12 log has the details"}
	var known httpError
	var problems model.Problems
	var refused authority.Refused
	switch {
	case errors.As(err, &known):
		status, body.Error = known.status, known.message
	case errors.As(err, &problems):
		status, body = http.StatusUnprocessableEntity, errorBody{Error: "some settings need attention", Problems: problems}
	case errors.Is(err, auth.ErrCodeNeeded):
		status, body = http.StatusUnauthorized, errorBody{Error: auth.ErrCodeNeeded.Error(), CodeNeeded: true}
	case errors.Is(err, auth.ErrWrongCode):
		status, body = http.StatusUnauthorized, errorBody{Error: auth.ErrWrongCode.Error(), CodeNeeded: true}
	case errors.Is(err, auth.ErrDenied), errors.Is(err, auth.ErrExpired):
		status, body.Error = http.StatusUnauthorized, err.Error()
	case errors.As(err, &refused):
		status, body.Error = http.StatusUnprocessableEntity, refused.Error()
	case errors.Is(err, hosts.ErrInvalid):
		status, body.Error = http.StatusBadRequest, strings.TrimPrefix(err.Error(), hosts.ErrInvalid.Error()+": ")
	case errors.Is(err, rules.ErrInvalid):
		status, body.Error = http.StatusConflict, strings.TrimPrefix(err.Error(), rules.ErrInvalid.Error()+": ")
	case errors.Is(err, bundle.ErrUnreadable), errors.Is(err, bundle.ErrNewer):
		status, body.Error = http.StatusBadRequest, err.Error()
	case errors.Is(err, store.ErrNotActive):
		status, body.Error = http.StatusServiceUnavailable, "another control host is taking over; try again in a moment"
	case errors.Is(err, store.ErrNotFound):
		status, body.Error = http.StatusNotFound, "this no longer exists"
	case errors.Is(err, store.ErrConflict), errors.Is(err, store.ErrLastAdmin), errors.Is(err, acme.ErrNoAccount), errors.Is(err, xds.ErrRejected), errors.Is(err, hosts.ErrHeldBack), errors.Is(err, hosts.ErrLastHost), errors.Is(err, hosts.ErrNoUpdate), errors.Is(err, xds.ErrUnconfirmed):
		status, body.Error = http.StatusConflict, err.Error()
	default:
		slog.Error("request failed", "err", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // nobody is left to tell if this fails
}
