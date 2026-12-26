package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

func (s *Server) certificateRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/certificates", auth.RoleReader, s.listCertificates)
	s.read(mux, "GET /api/v1/certificates/{id}", auth.RoleReader, s.lookIntoCertificate)
	s.read(mux, "GET /api/v1/certificates/{id}/served", auth.RoleReader, s.servedCertificate)
	s.read(mux, "POST /api/v1/certificates/inspect", auth.RoleOperator, s.inspectCertificate)
	s.change(mux, "POST /api/v1/certificates", auth.RoleOperator, "ordered certificate", s.orderCertificate)
	s.change(mux, "POST /api/v1/certificates/import", auth.RoleOperator, "imported certificate", s.importCertificate)
	s.change(mux, "POST /api/v1/certificates/{id}/retry", auth.RoleOperator, "retried certificate", func(r *http.Request) (string, any, error) {
		return r.PathValue("id"), nil, s.ACME.Retry(r.Context(), r.PathValue("id"))
	})
	s.change(mux, "DELETE /api/v1/certificates/{id}", auth.RoleOperator, "deleted certificate", s.deleteCertificate)
	s.read(mux, "GET /api/v1/acme/providers", auth.RoleReader, func(*http.Request) (any, error) { return acme.Providers, nil })
	s.read(mux, "GET /api/v1/acme/account", auth.RoleOperator, func(r *http.Request) (any, error) {
		a, err := s.ACME.Account(r.Context())
		if errors.Is(err, acme.ErrNoAccount) {
			return map[string]any{"configured": false}, nil
		} else if err != nil {
			return nil, err
		}
		return map[string]any{"configured": true, "account": a.Redacted()}, nil
	})
	s.change(mux, "PUT /api/v1/acme/account", auth.RoleAdmin, "changed DNS provider", func(r *http.Request) (string, any, error) {
		var in acme.Account
		if err := decode(r, &in); err != nil {
			return "", nil, err
		}
		if err := s.ACME.SetAccount(r.Context(), in); err != nil {
			return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
		}
		return in.Provider, nil, nil
	})
}

func (s *Server) orderCertificate(r *http.Request) (string, any, error) {
	var in struct {
		Names []string
		Kind  string
	}
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	if in.Kind == "" {
		in.Kind = certs.ECDSA256
	}
	if !slices.Contains(certs.Kinds, in.Kind) {
		return "", nil, httpError{http.StatusUnprocessableEntity, "choose a kind of key"}
	}
	names := []string{}
	for _, n := range in.Names {
		n = strings.ToLower(strings.TrimSpace(n))
		if !model.ValidHost(n) || !strings.Contains(strings.TrimPrefix(n, "*."), ".") {
			return "", nil, httpError{http.StatusUnprocessableEntity, "\"" + n + "\" is not a public hostname such as *.example.com"}
		}
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	if len(names) == 0 || len(names) > certs.MaxNames {
		return "", nil, httpError{http.StatusUnprocessableEntity, "enter between 1 and 100 hostnames"}
	}
	if _, err := s.ACME.Account(r.Context()); err != nil {
		return "", nil, err
	}
	c := store.Certificate{ID: uuid.NewString(), Names: names, Source: store.SourceACME, Status: store.CertPending, KeyKind: in.Kind}
	if err := s.Store.PutCertificate(r.Context(), c); err != nil {
		return "", nil, err
	}
	s.ACME.Wake()
	return strings.Join(names, ", "), c, nil
}

func (s *Server) importCertificate(r *http.Request) (string, any, error) {
	var in struct{ Chain, Key string }
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	pair, err := certs.Parse([]byte(in.Chain), []byte(in.Key))
	if err != nil {
		return "", nil, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	c := store.Certificate{ID: uuid.NewString(), Names: certs.Names(pair.Leaf), Source: store.SourceImport, Status: store.CertReady,
		NotAfter: pair.Leaf.NotAfter.Unix(), Chain: in.Chain}
	if err := s.Store.SaveIssued(r.Context(), c, pair.Key); err != nil {
		return "", nil, err
	}
	return s.serve(r.Context(), c)
}

// serve gives a new certificate to the proxy, which is the final judge, for example of key sizes. What it
// refuses is not kept.
func (s *Server) serve(ctx context.Context, c store.Certificate) (string, any, error) {
	if err := s.refresh(ctx); err != nil {
		return "", nil, errors.Join(err, s.Store.DeleteCertificate(ctx, c.ID), s.refresh(ctx))
	}
	return strings.Join(c.Names, ", "), c, nil
}

// refresh sends stored secrets to the proxy. A slow proxy still gets them, so that is not an error; only
// a refusal is, and what was stored must then go again.
func (s *Server) refresh(ctx context.Context) error {
	if err := s.Control.Refresh(ctx); !errors.Is(err, xds.ErrUnconfirmed) {
		return err
	}
	return nil
}

func (s *Server) deleteCertificate(r *http.Request) (string, any, error) {
	id := r.PathValue("id")
	if err := s.Store.DeleteCertificate(r.Context(), id); err != nil {
		return "", nil, err
	}
	return id, nil, s.refresh(r.Context())
}
