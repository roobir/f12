// Package acme issues and renews certificates with DNS-01, which works for wildcards and for
// servers that the internet cannot reach.
package acme

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/roobir/f12/internal/store"
)

const accountSecret = "acme-account"

// Account is the ACME and DNS configuration, stored as one encrypted secret.
type Account struct {
	Email     string            `json:"email"`
	Directory string            `json:"directory"` // empty = Let's Encrypt production
	Provider  string            `json:"provider"`
	Fields    map[string]string `json:"fields"`
	Resolvers []string          `json:"resolvers"` // empty = public resolvers
	Services  []Service         `json:"services,omitempty"`
}

// ErrNoAccount means no DNS provider has been configured yet.
var ErrNoAccount = errors.New("set up a DNS provider first")

// Account loads the configured account.
func (m *Manager) Account(ctx context.Context) (*Account, error) {
	raw, err := m.store.Secret(ctx, accountSecret)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrNoAccount
	} else if err != nil {
		return nil, err
	}
	var a Account
	return &a, json.Unmarshal(raw, &a)
}

// SetAccount checks and stores the account. An empty secret field keeps its stored value, because
// the browser never gets to see it.
func (m *Manager) SetAccount(ctx context.Context, a Account) error {
	if old, err := m.Account(ctx); err == nil {
		a.keepSecrets(old)
	} else if !errors.Is(err, ErrNoAccount) {
		return err
	}
	if err := a.Check(); err != nil {
		return err
	}
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	if err := m.store.SetSecret(ctx, accountSecret, raw); err != nil {
		return err
	}
	m.Wake()
	return nil
}

// secretFields lists the fields of a provider that must never be shown again.
func secretFields(id string) []string {
	var names []string
	for _, p := range Providers {
		for _, f := range p.Fields {
			if p.ID == id && f.Secret {
				names = append(names, f.Name)
			}
		}
	}
	return names
}

// Redacted is a copy that is safe to send to the browser.
func (a *Account) Redacted() Account {
	out := *a
	out.Fields = withoutSecrets(a.Provider, a.Fields)
	out.Services = slices.Clone(a.Services)
	for i, s := range out.Services {
		out.Services[i].Fields = withoutSecrets(s.Provider, s.Fields)
	}
	return out
}

func withoutSecrets(provider string, fields map[string]string) map[string]string {
	out := maps.Clone(fields)
	for _, name := range secretFields(provider) {
		delete(out, name)
	}
	return out
}

// Check reports whether the settings are complete enough to create the provider.
func (a *Account) Check() error { _, err := a.provider(); return err }

// keepSecrets fills in the secrets that the browser left empty because it never got to see them.
func (a *Account) keepSecrets(old *Account) {
	keepFrom(a.Provider, a.Fields, old.Provider, old.Fields)
	for _, s := range a.Services {
		if i := slices.IndexFunc(old.Services, func(o Service) bool { return o.ID == s.ID }); i >= 0 {
			keepFrom(s.Provider, s.Fields, old.Services[i].Provider, old.Services[i].Fields)
		}
	}
}

func keepFrom(provider string, fields map[string]string, oldProvider string, old map[string]string) {
	if provider != oldProvider || fields == nil {
		return
	}
	secret := secretFields(provider)
	for name := range old {
		if !slices.Contains(secret, name) && fields[name] != old[name] {
			return // such as another address, which must not get the secret of this one
		}
	}
	for _, name := range secret {
		if fields[name] == "" {
			fields[name] = old[name]
		}
	}
}
