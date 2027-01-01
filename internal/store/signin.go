package store

// Client secrets for the sign-in of visitors.
//
// A secret belongs to a provider and to the address where it may be sent. Somebody who can edit
// providers, but does not know the secret, could otherwise have it sent to a server of their own.

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
)

// ClientSecret is what a provider knows F12 by. Secret is empty in lists.
type ClientSecret struct {
	Provider string `json:"provider"`
	TokenURL string `json:"tokenUrl"`
	Secret   string `json:"secret,omitempty"`
}

const clientSecrets = "sign-in-client/"

func (c ClientSecret) name() string { return clientSecrets + c.Provider + "/" + c.TokenURL }

// SetClientSecret stores a client secret.
func (s *Store) SetClientSecret(ctx context.Context, c ClientSecret) error {
	return s.SetSecret(ctx, c.name(), []byte(c.Secret))
}

// ClientSecret returns the secret for this provider and address, or ErrNotFound.
func (s *Store) ClientSecret(ctx context.Context, provider, tokenURL string) ([]byte, error) {
	return s.Secret(ctx, ClientSecret{Provider: provider, TokenURL: tokenURL}.name())
}

// ClientSecrets lists which client secrets are stored, without the secrets.
func (s *Store) ClientSecrets(ctx context.Context) ([]ClientSecret, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM secrets WHERE name LIKE ? ORDER BY name`, clientSecrets+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ClientSecret{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		provider, tokenURL, _ := strings.Cut(strings.TrimPrefix(name, clientSecrets), "/")
		out = append(out, ClientSecret{Provider: provider, TokenURL: tokenURL})
	}
	return out, rows.Err()
}

// SessionKey returns the key that protects the sessions of visitors who used this provider. It
// makes one the first time.
func (s *Store) SessionKey(ctx context.Context, provider string) ([]byte, error) {
	return s.ownKey(ctx, "sign-in-session/"+provider)
}

// CookieKey returns the key that encrypts the cookies which keep visitors on one server. It is made
// when it is first needed. With another key, visitors only get a server like new ones.
func (s *Store) CookieKey(ctx context.Context) ([]byte, error) {
	return s.ownKey(ctx, "persistence-cookies")
}

func (s *Store) ownKey(ctx context.Context, name string) ([]byte, error) {
	key, err := s.Secret(ctx, name)
	if !errors.Is(err, ErrNotFound) {
		return key, err
	}
	key = make([]byte, 32)
	rand.Read(key) // never fails, see its documentation
	return key, s.SetSecret(ctx, name, key)
}

func (s *Store) importClientSecrets(ctx context.Context, tx *txn, secrets []ClientSecret) error {
	for _, c := range secrets {
		if err := s.setSecret(ctx, tx, c.name(), []byte(c.Secret)); err != nil {
			return err
		}
	}
	return nil
}
