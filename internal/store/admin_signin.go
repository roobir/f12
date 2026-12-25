package store

// Signing in to F12 itself with a provider.

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/model"
)

// AdminSignIn is how people sign in to F12 with a provider. It is not part of the draft: going back to
// an older version must not lock anybody out, and those who edit sites must not choose who gets in.
type AdminSignIn struct {
	Provider model.IdentityProvider `json:"provider"` // a copy, for the same reason
	// Address is F12's own, as people open it.
	Address string `json:"address"`
	// Roles names the groups at the provider that have each role. Nobody else gets in.
	Roles map[string][]string `json:"roles"`
}

const adminSignIn = "admin-sign-in"

// AdminSignIn returns the settings, or ErrNotFound while only passwords work.
func (s *Store) AdminSignIn(ctx context.Context) (*AdminSignIn, error) {
	raw, err := s.Secret(ctx, adminSignIn)
	if err != nil {
		return nil, err
	}
	var a AdminSignIn
	return &a, json.Unmarshal(raw, &a)
}

// SetAdminSignIn saves the settings. Everybody who came in with the ones before has to sign in again.
func (s *Store) SetAdminSignIn(ctx context.Context, a *AdminSignIn) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx *txn) error {
		return errors.Join(s.setSecret(ctx, tx, adminSignIn, raw), endExternalSessions(ctx, tx))
	})
}

// DropAdminSignIn goes back to passwords only.
func (s *Store) DropAdminSignIn(ctx context.Context) error {
	return s.tx(ctx, func(tx *txn) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, adminSignIn); err != nil {
			return err
		}
		return endExternalSessions(ctx, tx)
	})
}

func endExternalSessions(ctx context.Context, tx *txn) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE identity <> '')`)
	return err
}

// ExternalUser finds the account of somebody whom a provider vouched for and gives it the role that
// the provider says. The first time it makes an account, with the first of the names that is free.
func (s *Store) ExternalUser(ctx context.Context, issuer, subject, role string, names ...string) (*User, error) {
	identity := issuer + " " + subject // an issuer is an address, so it has no space
	var u *User
	err := s.tx(ctx, func(tx *txn) error {
		for _, name := range names {
			_, err := tx.ExecContext(ctx, `INSERT INTO users (id, name, password, role, view, created_at, identity)
				SELECT ?, ?, '', ?, 'enterprise', ?, ? WHERE NOT EXISTS (SELECT 1 FROM users WHERE identity = ?) ON CONFLICT DO NOTHING`,
				uuid.NewString(), name, role, time.Now().Unix(), identity, identity)
			if err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx, `UPDATE users SET role = ? WHERE identity = ?`, role, identity)
		if err := affected(res, err, ErrConflict); err != nil {
			return err
		}
		u, err = scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users u WHERE u.identity = ?`, identity))
		return err
	})
	return u, err
}
