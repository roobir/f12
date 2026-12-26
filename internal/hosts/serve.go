package hosts

// The control host's interface for other hosts. It has its own port, speaks TLS 1.3 only and
// knows hosts by their certificate, never by what they claim.

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/store"
)

const (
	maxReport  = 8 << 20
	maxRequest = 16 << 10
	maxText    = 2000 // of a message that ends up on the hosts page
	storeEvery = time.Minute
)

// TLS returns the settings of the port for hosts. A certificate is optional, as a new host has
// none yet; every path but joining insists on one.
func (s *Service) TLS() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, NextProtos: []string{"h2"}, ClientAuth: tls.VerifyClientCertIfGiven, ClientCAs: s.root.Pool(),
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return s.certificate() }}
}

// certificate returns the control host's own certificate and replaces it in time.
func (s *Service) certificate() (*tls.Certificate, error) {
	s.certMu.Lock()
	defer s.certMu.Unlock()
	if s.cert == nil || pki.DueForRenewal(s.cert.Leaf) {
		c, err := s.root.Control()
		if err != nil {
			return nil, err
		}
		s.cert = c
	}
	return s.cert, nil
}

// Handler serves the paths of package link.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+link.JoinPath, s.join)
	mux.Handle("POST "+link.RenewPath, s.known(s.renew))
	mux.Handle("GET "+link.ConfigPath, s.known(s.config))
	mux.Handle("GET "+link.BlockPath, s.known(s.blocked))
	mux.Handle("POST "+link.ReportPath, s.known(s.report))
	mux.Handle("POST "+link.AttackPath, s.known(s.attacks))
	mux.Handle("POST "+link.AccessPath, s.known(s.requests))
	mux.Handle("GET "+link.UpdatePath+"{version}/{file}", s.known(s.binary))
	mux.Handle("GET "+link.RulesPath+"{version}", s.known(s.rules))
	return mux
}

// known admits hosts that are still on the list. It asks the database every time, so removing a
// host works at once, no matter how long its certificate is still valid.
func (s *Service) known(next func(http.ResponseWriter, *http.Request, *store.Host)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.TLS.PeerCertificates) == 0 || time.Now().After(r.TLS.PeerCertificates[0].NotAfter) {
			http.Error(w, "a valid host certificate is required", http.StatusUnauthorized)
			return
		}
		h, err := s.store.Host(r.Context(), r.TLS.PeerCertificates[0].Subject.CommonName)
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "this host was removed", http.StatusForbidden)
			return
		} else if err != nil {
			failed(w, "read a host", err)
			return
		}
		s.mu.Lock()
		s.touch(h, r)
		s.mu.Unlock()
		next(w, r, h)
	})
}

func (s *Service) report(w http.ResponseWriter, r *http.Request, h *store.Host) {
	var in link.Report
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxReport)).Decode(&in); err != nil {
		http.Error(w, "unreadable report", http.StatusBadRequest)
		return
	}
	in.Version, in.Engine, in.Problem = clip(in.Version, 64), clip(in.Engine, 64), clip(in.Problem, maxText)
	if u := in.Updates; u != nil {
		u.Platform, u.Tried, u.Problem, u.Undone = clip(u.Platform, 64), clip(u.Tried, 64), clip(u.Problem, maxText), clip(u.Undone, maxText)
	}
	if in.Shared != nil {
		in.Shared.Address = clip(in.Shared.Address, 64)
	}
	s.mu.Lock()
	st := s.touch(h, r)
	st.report, st.at = &in, st.contact
	if v, _ := s.current(*h).verdict(&in); v == Current {
		st.sound = true
	}
	s.count(h, &in)
	update, ended := s.turn(h, &in)
	compared, away, check := s.compared(h), s.standby[h.ID], s.asked(h)
	store := time.Since(st.stored) > storeEvery || in.Version != h.Version || in.Engine != h.Engine
	if store {
		st.stored = st.at
	}
	s.reported.wake()
	s.mu.Unlock()
	if ended != nil {
		s.store.AddNews(r.Context(), *ended)
	}
	if store {
		if err := s.store.SeenHost(r.Context(), h.ID, in.Version, in.Engine); err != nil {
			slog.Error("record a host's report", "host", h.Name, "err", err)
		}
	}
	answer(w, link.Reply{Watched: s.Watched() || compared, Standby: &away, Check: check, Update: update})
}

// clip never leaves half a character behind, which PostgreSQL would refuse to store.
func clip(text string, limit int) string {
	return strings.ToValidUTF8(text[:min(len(text), limit)], "")
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v) // the host asks again if it is lost
}

func failed(w http.ResponseWriter, what string, err error) {
	if !errors.Is(err, context.Canceled) {
		slog.Error(what, "err", err)
	}
	http.Error(w, "the control host has a problem; its log has the details", http.StatusInternalServerError)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
