package api

// Certificates that an authority signs by hand: F12 makes the key and the request, and takes the answer.

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func (s *Server) requestRoutes(mux *http.ServeMux) {
	s.change(mux, "POST /api/v1/certificates/requests", auth.RoleOperator, "created certificate request", s.newRequest)
	s.read(mux, "GET /api/v1/certificates/{id}/request", auth.RoleOperator, func(r *http.Request) (any, error) {
		open, err := s.Store.Request(r.Context(), r.PathValue("id"))
		return shown(open), err
	})
	s.change(mux, "POST /api/v1/certificates/{id}/request", auth.RoleOperator, "created certificate request", s.renewByRequest)
	s.change(mux, "DELETE /api/v1/certificates/{id}/request", auth.RoleOperator, "dropped certificate request", s.dropRequest)
	s.change(mux, "PUT /api/v1/certificates/{id}/signed", auth.RoleOperator, "installed signed certificate", s.completeRequest)
}

// shown leaves out the key, which never leaves F12.
func shown(r *certs.Request) any {
	if r == nil {
		return nil
	}
	return map[string]any{"csr": r.CSR, "kind": r.Kind, "names": r.Names, "subject": r.Subject}
}

func (s *Server) newRequest(r *http.Request) (string, any, error) {
	var in struct {
		Names   []string
		Kind    string
		Subject certs.Subject
	}
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	names := []string{}
	for _, n := range in.Names {
		n = strings.ToLower(strings.TrimSpace(n))
		if !model.ValidHost(n) {
			return "", nil, httpError{http.StatusUnprocessableEntity, "\"" + n + "\" is not a hostname"}
		}
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	if len(names) > maxNames {
		return "", nil, httpError{http.StatusUnprocessableEntity, "enter between 1 and 100 hostnames"}
	}
	c := store.Certificate{ID: uuid.NewString(), Names: names, Source: store.SourceRequest, Status: store.CertPending}
	return s.ask(r, c, in.Kind, names, in.Subject)
}

// renewByRequest asks for the successor of a certificate, with a new key. The old one stays in use until then.
func (s *Server) renewByRequest(r *http.Request) (string, any, error) {
	c, err := s.Store.Certificate(r.Context(), r.PathValue("id"))
	if err != nil {
		return "", nil, err
	}
	if c.Source == store.SourceACME || c.Chain == "" {
		return "", nil, httpError{http.StatusConflict, "only a certificate that F12 did not order itself can be renewed this way"}
	}
	if c.Requested {
		return "", nil, httpError{http.StatusConflict, "there already is an open request for this certificate"}
	}
	kind, names, subject, err := certs.Again([]byte(c.Chain))
	if err != nil {
		return "", nil, err
	}
	return s.ask(r, *c, kind, names, subject)
}

func (s *Server) ask(r *http.Request, c store.Certificate, kind string, names []string, subject certs.Subject) (string, any, error) {
	request, err := certs.NewRequest(kind, names, subject)
	if err != nil {
		return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	if err := s.Store.AddRequest(r.Context(), c, request); err != nil {
		return "", nil, err
	}
	return strings.Join(names, ", "), map[string]any{"id": c.ID, "csr": request.CSR}, nil
}

func (s *Server) dropRequest(r *http.Request) (string, any, error) {
	c, err := s.Store.Certificate(r.Context(), r.PathValue("id"))
	if err != nil {
		return "", nil, err
	}
	if c.Chain == "" { // nothing is left of it without the request
		return strings.Join(c.Names, ", "), nil, s.Store.DeleteCertificate(r.Context(), c.ID)
	}
	return strings.Join(c.Names, ", "), nil, s.Store.DropRequest(r.Context(), c.ID)
}

func (s *Server) completeRequest(r *http.Request) (string, any, error) {
	var in struct{ Chain string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	ctx, id := r.Context(), r.PathValue("id")
	old, err := s.Store.Certificate(ctx, id)
	if err != nil {
		return "", nil, err
	}
	request, err := s.Store.Request(ctx, id)
	if err != nil {
		return "", nil, err
	}
	pair, err := request.Complete([]byte(in.Chain))
	if err != nil {
		return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	for _, n := range request.Names {
		if !slices.ContainsFunc(pair.Leaf.DNSNames, func(have string) bool { return model.CertCovers(have, n) }) {
			return "", nil, httpError{http.StatusUnprocessableEntity, "the certificate is not valid for " + n + ", which was in the request"}
		}
	}
	c := *old
	c.Names, c.Status, c.NotAfter, c.Chain, c.LastError = pair.Leaf.DNSNames, store.CertReady, pair.Leaf.NotAfter.Unix(), string(pair.Chain), ""
	var oldKey []byte
	if old.Chain != "" {
		if oldKey, err = s.Store.Secret(ctx, store.KeySecret(id)); err != nil {
			return "", nil, err
		}
	}
	if err := s.Store.SaveIssued(ctx, c, pair.Key); err != nil {
		return "", nil, err
	}
	if err := s.refresh(ctx); err != nil { // the proxy refuses it: back to how it was, with the request still open
		if old.Chain != "" {
			err = errors.Join(err, s.Store.SaveIssued(ctx, *old, oldKey))
		}
		return "", nil, errors.Join(err, s.Store.AddRequest(ctx, *old, request), s.refresh(ctx))
	}
	return strings.Join(c.Names, ", "), c, s.Store.DropRequest(ctx, id)
}
