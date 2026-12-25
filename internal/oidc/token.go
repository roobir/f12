package oidc

// Checking an ID token. Nothing in it counts before its signature is verified.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// Person is who signed in, as the provider knows them.
type Person struct {
	Issuer, Subject string   // together they never change and belong to nobody else
	Name            string   // for people to read; not proof of anything
	Groups          []string // as in the claim of the provider
}

// Only signatures with a public key: with a shared one, anybody who knows the client secret could sign.
var algorithms = []jose.SignatureAlgorithm{jose.RS256, jose.RS384, jose.RS512, jose.PS256, jose.PS384, jose.PS512,
	jose.ES256, jose.ES384, jose.ES512, jose.EdDSA}

const (
	clockDrift = time.Minute
	maxSubject = 255 // the limit in the standard
)

func (l Login) keys(ctx context.Context, client *http.Client) (*jose.JSONWebKeySet, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.Provider.KeysURL, nil)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Keys []json.RawMessage `json:"keys"`
	}
	status, err := fetch(client, req, &raw)
	if err != nil || status != http.StatusOK {
		return nil, errors.Join(fmt.Errorf("could not read the keys of the provider (status %d)", status), err)
	}
	set := &jose.JSONWebKeySet{}
	for _, one := range raw.Keys {
		var key jose.JSONWebKey
		if key.UnmarshalJSON(one) == nil && key.IsPublic() && key.Use != "enc" { // a kind that F12 does not know is no reason to stop
			set.Keys = append(set.Keys, key)
		}
	}
	return set, nil
}

func (l Login) check(raw string, keys *jose.JSONWebKeySet, nonce string) (*Person, error) {
	token, err := jwt.ParseSigned(raw, algorithms)
	if err != nil {
		return nil, fmt.Errorf("the ID token cannot be read: %w", err)
	}
	var std jwt.Claims
	var own struct {
		Nonce    string `json:"nonce"`
		Party    string `json:"azp"`
		Username string `json:"preferred_username"`
		Email    string `json:"email"`
	}
	all := map[string]any{}
	if err := verified(token, keys, &std, &own, &all); err != nil {
		return nil, err
	}
	switch {
	case std.Issuer != l.Provider.Issuer:
		return nil, fmt.Errorf("the ID token is from %.200q", std.Issuer)
	case !std.Audience.Contains(l.Provider.ClientID), own.Party != "" && own.Party != l.Provider.ClientID, len(std.Audience) > 1 && own.Party == "":
		return nil, errors.New("the ID token is for another application")
	case nonce == "" || own.Nonce != nonce:
		return nil, errors.New("the ID token belongs to another sign-in")
	case std.Expiry == nil:
		return nil, errors.New("the ID token never expires")
	case std.Subject == "" || len(std.Subject) > maxSubject:
		return nil, errors.New("the ID token does not say who it is about")
	}
	if err := std.ValidateWithLeeway(jwt.Expected{Time: time.Now()}, clockDrift); err != nil {
		return nil, fmt.Errorf("the ID token is not valid now; check the clocks: %w", err)
	}
	p := &Person{Issuer: std.Issuer, Subject: std.Subject, Groups: texts(all[l.Provider.Groups])}
	for _, name := range []string{own.Username, own.Email, std.Subject} {
		if name != "" {
			p.Name = name
			break
		}
	}
	return p, nil
}

// verified tries the keys that may have signed the token. Not every provider names the key.
func verified(token *jwt.JSONWebToken, keys *jose.JSONWebKeySet, into ...any) error {
	id := token.Headers[0].KeyID
	for _, key := range keys.Keys {
		if id != "" && key.KeyID != "" && key.KeyID != id {
			continue
		}
		if token.Claims(key, into...) == nil {
			return nil
		}
	}
	return errors.New("the signature of the ID token is not from this provider")
}

// texts reads a claim that is a list or a single value.
func texts(claim any) []string {
	switch v := claim.(type) {
	case string:
		return []string{v}
	case []any:
		out := []string{}
		for _, one := range v {
			if s, ok := one.(string); ok && !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
