package api

// Figures for Prometheus, VictoriaMetrics and other programs that collect them. They need a token of their own, which
// opens nothing else.

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

const metricsSecret = "metrics-token" // its value is the hash of the token

func (s *Server) metricsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /metrics", s.metrics)
	s.read(mux, "GET /api/v1/metrics-access", auth.RoleAdmin, func(r *http.Request) (any, error) {
		_, err := s.Store.Secret(r.Context(), metricsSecret)
		if errors.Is(err, store.ErrNotFound) {
			return map[string]bool{"on": false}, nil
		}
		return map[string]bool{"on": true}, err
	})
	s.change(mux, "POST /api/v1/metrics-access", auth.RoleAdmin, "made a token for metrics", func(r *http.Request) (string, any, error) {
		token := auth.Token()
		return "", map[string]string{"token": token}, s.Store.SetSecret(r.Context(), metricsSecret, []byte(auth.TokenHash(token)))
	})
	s.change(mux, "DELETE /api/v1/metrics-access", auth.RoleAdmin, "turned metrics off", func(r *http.Request) (string, any, error) {
		return "", nil, s.Store.DeleteSecret(r.Context(), metricsSecret)
	})
}

func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	hash, err := s.Store.Secret(r.Context(), metricsSecret)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		fail(w, err)
		return
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(auth.TokenHash(token)), hash) != 1 {
		w.Header().Set("WWW-Authenticate", `Bearer realm="F12 metrics"`)
		http.Error(w, "this needs the token from Operations, Container", http.StatusUnauthorized)
		return
	}
	certificates, err := s.Store.Certificates(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write(s.exposition(certificates)) // a reader that has gone needs no answer
}
