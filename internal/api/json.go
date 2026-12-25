package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

const maxBody = 4 << 20 // a certificate chain or a large site list fits easily

func decode(r *http.Request, v any) error { return decodeUpTo(r, v, maxBody) }

func decodeUpTo(r *http.Request, v any, limit int64) error {
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, limit))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return httpError{http.StatusRequestEntityTooLarge, "the request is too large"}
		}
		return httpError{http.StatusBadRequest, "the request is not valid: " + err.Error()}
	}
	return nil
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Cache-Control", "no-store")
	if v == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Debug("response not delivered", "err", err)
	}
}
