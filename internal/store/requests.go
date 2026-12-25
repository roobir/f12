package store

// Certificate requests that wait for an authority. They hold a private key, so they are secrets.

import (
	"context"
	"encoding/json"

	"github.com/roobir/f12/internal/certs"
)

func requestSecret(certID string) string { return "cert-request/" + certID }

// AddRequest stores a certificate row together with its request. The certificate in use, if any, stays.
func (s *Store) AddRequest(ctx context.Context, c Certificate, r *certs.Request) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx *txn) error {
		if err := s.setSecret(ctx, tx, requestSecret(c.ID), raw); err != nil {
			return err
		}
		return putCertificate(ctx, tx, c)
	})
}

// Request returns the open request of a certificate, or ErrNotFound.
func (s *Store) Request(ctx context.Context, certID string) (*certs.Request, error) {
	raw, err := s.Secret(ctx, requestSecret(certID))
	if err != nil {
		return nil, err
	}
	var r certs.Request
	return &r, json.Unmarshal(raw, &r)
}

// DropRequest forgets an open request and its key.
func (s *Store) DropRequest(ctx context.Context, certID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, requestSecret(certID))
	return affected(res, err, ErrNotFound)
}

// Certificate returns one certificate.
func (s *Store) Certificate(ctx context.Context, id string) (*Certificate, error) {
	list, err := s.Certificates(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range list {
		if c.ID == id {
			return &c, nil
		}
	}
	return nil, ErrNotFound
}
