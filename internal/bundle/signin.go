package bundle

// Client secrets for the sign-in of visitors. The keys of their sessions stay, so visitors sign in
// again after a move.

import (
	"context"
	"errors"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// clientSecrets returns those that the providers in the draft use now.
func clientSecrets(ctx context.Context, st *store.Store, c *model.Config) (out []store.ClientSecret, err error) {
	for _, p := range c.Identity {
		secret, err := st.ClientSecret(ctx, p.ID, p.TokenURL)
		if errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		out = append(out, store.ClientSecret{Provider: p.ID, TokenURL: p.TokenURL, Secret: string(secret)})
	}
	return out, nil
}

// newSecrets leaves out what is already here, like everything that has no draft.
func (b *Bundle) newSecrets(ctx context.Context, st *store.Store) (out []store.ClientSecret, err error) {
	for _, c := range b.ClientSecrets {
		if _, err := st.ClientSecret(ctx, c.Provider, c.TokenURL); errors.Is(err, store.ErrNotFound) {
			out = append(out, c)
		} else if err != nil {
			return nil, err
		}
	}
	return out, nil
}
