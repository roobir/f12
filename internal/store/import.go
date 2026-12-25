package store

// Loading what another installation exported.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/roobir/f12/internal/model"
)

// CertificateWithKey is a certificate that comes from elsewhere. Key is empty if it still has to
// be issued.
type CertificateWithKey struct {
	Certificate
	Key []byte
}

// Import changes the draft and adds certificates and client secrets, all or nothing. Merging replaces objects with
// the same ID, adds the others and leaves the settings alone.
func (s *Store) Import(ctx context.Context, c *model.Config, merge bool, certs []CertificateWithKey, secrets []ClientSecret) error {
	return s.change(ctx, func(tx *txn) error {
		load := replaceDraft
		if merge {
			load = mergeDraft
		}
		if err := load(ctx, tx, c); err != nil {
			return err
		}
		for _, x := range certs {
			if len(x.Key) > 0 {
				if err := s.setSecret(ctx, tx, KeySecret(x.ID), x.Key); err != nil {
					return err
				}
			}
			if err := putCertificate(ctx, tx, x.Certificate); err != nil {
				return err
			}
		}
		return s.importClientSecrets(ctx, tx, secrets)
	})
}

func mergeDraft(ctx context.Context, tx *txn, c *model.Config) error {
	objects, err := split(c)
	if err != nil {
		return err
	}
	var problems model.Problems
	for _, o := range objects {
		if o.Kind == "settings" {
			continue
		}
		var other string
		err := tx.QueryRowContext(ctx, `SELECT id FROM objects WHERE kind = ? AND name = ? AND id <> ?`, o.Kind, o.name, o.ID).Scan(&other)
		if err == nil {
			problems = append(problems, model.Problem{Kind: o.Kind, ID: o.ID, Field: "name",
				Message: fmt.Sprintf("There already is another object named %q under %s; rename one of them", o.name, o.Kind)})
			continue
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		err = tx.QueryRowContext(ctx, `SELECT version FROM objects WHERE kind = ? AND id = ?`, o.Kind, o.ID).Scan(&o.Version)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err := put(ctx, tx, o.Object); err != nil {
			return err
		}
	}
	if len(problems) > 0 {
		return problems
	}
	return nil
}
