package api

// Certificates that F12 signs itself: with its own small authority, or each with its own key.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/authority"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

func (s *Server) authorityRoutes(mux *http.ServeMux) {
	s.read(mux, "GET /api/v1/authority", auth.RoleReader, func(r *http.Request) (any, error) {
		root, err := s.Own.Get(r.Context())
		if errors.Is(err, authority.ErrNone) {
			return map[string]any{"exists": false}, nil
		} else if err != nil {
			return nil, err
		}
		return shownAuthority(root)
	})
	s.change(mux, "PUT /api/v1/authority", auth.RoleAdmin, "created own authority", s.createAuthority)
	s.change(mux, "DELETE /api/v1/authority", auth.RoleAdmin, "deleted own authority", func(r *http.Request) (string, any, error) {
		return "", nil, s.Own.Delete(r.Context())
	})
	s.change(mux, "POST /api/v1/certificates/own", auth.RoleOperator, "signed certificate with own authority", s.ownCertificate)
	s.change(mux, "POST /api/v1/certificates/self", auth.RoleOperator, "made self-signed certificate", s.selfSignedCertificate)
	s.change(mux, "POST /api/v1/certificates/{id}/renew", auth.RoleOperator, "renewed self-signed certificate", s.renewSelfSigned)
}

func shownAuthority(root *authority.Root) (any, error) {
	about, err := certs.Describe([]byte(root.PEM()))
	if err != nil {
		return nil, err
	}
	return map[string]any{"exists": true, "domains": root.Domains(), "certificate": about[0]}, nil
}

func (s *Server) createAuthority(r *http.Request) (string, any, error) {
	var in struct {
		Name    string
		Domains []string
	}
	if err := decode(r, &in); err != nil {
		return "", nil, err
	}
	root, err := s.Own.Create(r.Context(), in.Name, in.Domains)
	if err != nil && !errors.Is(err, xds.ErrUnconfirmed) {
		return "", nil, err
	}
	out, err := shownAuthority(root)
	return root.Cert.Subject.CommonName, out, err
}

type wantedCertificate struct {
	Names []string
	Kind  string
	Days  int
}

// wanted reads which certificate to sign.
func wanted(r *http.Request) (in wantedCertificate, err error) {
	if err := decode(r, &in); err != nil {
		return in, err
	}
	if in.Kind == "" {
		in.Kind = certs.ECDSA256
	}
	if !slices.Contains(certs.Kinds, in.Kind) {
		return in, httpError{http.StatusUnprocessableEntity, "choose a kind of key"}
	}
	if in.Names, err = certs.CleanNames(in.Names); err != nil {
		return in, httpError{http.StatusUnprocessableEntity, err.Error()}
	}
	return in, nil
}

func (s *Server) ownCertificate(r *http.Request) (string, any, error) {
	in, err := wanted(r)
	if err != nil {
		return "", nil, err
	}
	c, err := s.Own.Order(r.Context(), in.Kind, in.Names)
	if err != nil {
		return "", nil, err
	}
	return s.serve(r.Context(), *c)
}

func (s *Server) selfSignedCertificate(r *http.Request) (string, any, error) {
	in, err := wanted(r)
	if err != nil {
		return "", nil, err
	}
	if in.Days < 1 || in.Days > certs.MaxDays {
		return "", nil, httpError{http.StatusUnprocessableEntity, "choose between 1 and 3650 days"}
	}
	c := store.Certificate{ID: uuid.NewString(), Names: in.Names, Source: store.SourceSelf, KeyKind: in.Kind}
	if err := s.signSelf(r.Context(), &c, time.Duration(in.Days)*24*time.Hour); err != nil {
		return "", nil, err
	}
	return s.serve(r.Context(), c)
}

func (s *Server) signSelf(ctx context.Context, c *store.Certificate, lasts time.Duration) error {
	pair, err := certs.Issue(c.KeyKind, c.Names, lasts, nil)
	if err != nil {
		return err
	}
	c.Status, c.NotAfter, c.Chain = store.CertReady, pair.Leaf.NotAfter.Unix(), string(pair.Chain)
	return s.Store.SaveIssued(ctx, *c, pair.Key)
}

// renewSelfSigned makes the same certificate again, with a new key. F12 does not do this by itself, as
// people may have told their devices to accept exactly the old one.
func (s *Server) renewSelfSigned(r *http.Request) (string, any, error) {
	c, err := s.Store.Certificate(r.Context(), r.PathValue("id"))
	if err != nil {
		return "", nil, err
	}
	if c.Source != store.SourceSelf {
		return "", nil, httpError{http.StatusConflict, "only a self-signed certificate can be renewed this way"}
	}
	leaf, err := certs.Leaf([]byte(c.Chain))
	if err != nil {
		return "", nil, err
	}
	if err := s.signSelf(r.Context(), c, leaf.NotAfter.Sub(leaf.NotBefore)); err != nil {
		return "", nil, err
	}
	return c.Names[0], c, s.refresh(r.Context())
}
