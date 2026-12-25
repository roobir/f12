package acme

// Taking the account to another installation.

import (
	"context"
	"errors"

	"github.com/roobir/f12/internal/store"
)

// Portable is an account with its key at the certificate authority, which is empty before the
// first order. It holds secrets.
type Portable struct {
	Account Account `json:"account"`
	Key     []byte  `json:"key,omitempty"`
}

// Export returns the account, or nil if there is none.
func (m *Manager) Export(ctx context.Context) (*Portable, error) {
	a, err := m.Account(ctx)
	if errors.Is(err, ErrNoAccount) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	key, err := m.store.Secret(ctx, a.keyName())
	if errors.Is(err, store.ErrNotFound) {
		err = nil
	}
	return &Portable{*a, key}, err
}

// Import stores an account from elsewhere.
func (m *Manager) Import(ctx context.Context, p *Portable) error {
	if len(p.Key) > 0 {
		if _, err := parseAccountKey(p.Key); err != nil {
			return err
		}
		if err := m.store.SetSecret(ctx, p.Account.keyName(), p.Key); err != nil {
			return err
		}
	}
	return m.SetAccount(ctx, p.Account)
}
