package oidc_test

// Signing in with a pretend provider, and everything that must be refused.

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/oidc"
	"github.com/roobir/f12/internal/oidc/oidctest"
)

func login(p *oidctest.Provider) oidc.Login {
	return oidc.Login{Provider: p.Model(), Secret: oidctest.Secret, Redirect: "https://f12.test/back"}
}

func TestLogin(t *testing.T) {
	p := oidctest.New(t)
	l, flow := login(p), oidc.NewFlow()
	address, err := l.Address(flow)
	if err != nil {
		t.Fatal(err)
	}
	state, code := p.SignIn(t, address)
	who, err := l.Finish(t.Context(), flow, state, code)
	if err != nil {
		t.Fatal(err)
	}
	if who.Issuer != p.URL || who.Subject != "1234" || who.Name != "Anna" || !slices.Equal(who.Groups, []string{"netops"}) {
		t.Errorf("%+v", who)
	}
	if _, err := l.Finish(t.Context(), flow, "other", code); err == nil {
		t.Error("an answer to somebody else's sign-in was taken")
	}
	l.Secret = "wrong"
	if _, err := l.Finish(t.Context(), flow, state, code); err == nil || !strings.Contains(err.Error(), "invalid_grant") {
		t.Error(err)
	}
}

func TestTokensThatProveNothing(t *testing.T) {
	for name, claims := range map[string]map[string]any{
		"from another provider": {"iss": "https://other.test"},
		"for another app":       {"aud": "other"},
		"for several apps":      {"aud": []string{"other", oidctest.ClientID}},
		"requested by another":  {"azp": "other"},
		"of another sign-in":    {"nonce": "other"},
		"expired":               {"exp": time.Now().Add(-time.Hour).Unix()},
		"without an end":        {"exp": nil},
		"about nobody":          {"sub": ""},
		"about an endless name": {"sub": strings.Repeat("x", 300)},
		"signed by somebody":    nil,
	} {
		p := oidctest.New(t)
		p.Claims = claims
		if claims == nil {
			p.Signer = oidctest.NewKey(t)
		}
		l, flow := login(p), oidc.NewFlow()
		address, err := l.Address(flow)
		if err != nil {
			t.Fatal(err)
		}
		state, code := p.SignIn(t, address)
		if who, err := l.Finish(t.Context(), flow, state, code); err == nil {
			t.Errorf("a token %s signs in %+v", name, who)
		}
	}
}

func TestOneGroupMayBeAText(t *testing.T) {
	p := oidctest.New(t)
	p.Claims = map[string]any{"groups": "admins", "preferred_username": nil, "email": "a@example.com"}
	l, flow := login(p), oidc.NewFlow()
	address, _ := l.Address(flow)
	state, code := p.SignIn(t, address)
	who, err := l.Finish(t.Context(), flow, state, code)
	if err != nil || !slices.Equal(who.Groups, []string{"admins"}) || who.Name != "a@example.com" {
		t.Errorf("%+v %v", who, err)
	}
}
