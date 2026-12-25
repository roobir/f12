package control

// Client secrets for the sites that need sign-in.

import (
	"context"
	"errors"

	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// signInSecrets returns the secrets for these settings. Sites of a provider without one stay closed.
func (c *Controller) signInSecrets(ctx context.Context, cfg *model.Config) (map[string]compile.SignInSecret, error) {
	out := map[string]compile.SignInSecret{}
	for _, p := range cfg.Identity {
		client, err := c.store.ClientSecret(ctx, p.ID, p.TokenURL)
		if errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		session, err := c.store.SessionKey(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		out[p.ID] = compile.SignInSecret{Client: client, Session: session}
	}
	return out, nil
}

// checkSignIn refuses to publish sites that nobody could use.
func (c *Controller) checkSignIn(ctx context.Context, cfg *model.Config) error {
	secrets, err := c.signInSecrets(ctx, cfg)
	if err != nil {
		return err
	}
	var out model.Problems
	for _, s := range cfg.Sites {
		if s.SignIn == nil || !s.Enabled {
			continue
		}
		if _, ok := secrets[s.SignIn.ProviderID]; !ok {
			out = append(out, model.Problem{Kind: "sites", ID: s.ID, Field: "signIn",
				Message: s.Name + ": an administrator has to enter the client secret of the identity provider, also after its token address changed"})
		}
	}
	if len(out) > 0 {
		return out
	}
	return nil
}
