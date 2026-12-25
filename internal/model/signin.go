package model

// Sign-in for visitors: who may use a site is decided by an identity provider (OpenID Connect).

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"crypto/x509"
)

// IdentityProvider is a server where visitors sign in, such as Radish, Keycloak or Entra ID. The
// client secret is not part of it, see package store.
type IdentityProvider struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Issuer   string `json:"issuer"`
	ClientID string `json:"clientId"`
	// The addresses are looked up once and saved, so that publishing never depends on the provider.
	AuthorizationURL string `json:"authorizationUrl"`
	TokenURL         string `json:"tokenUrl"`
	KeysURL          string `json:"keysUrl"`
	LogoutURL        string `json:"logoutUrl,omitempty"`
	// BasicAuth sends the client secret in a header instead of the form.
	BasicAuth bool     `json:"basicAuth,omitempty"`
	Scopes    []string `json:"scopes"`      // besides openid
	Groups    string   `json:"groupsClaim"` // the claim that lists the groups of a person
	CAPEM     string   `json:"caPem,omitempty"`
}

// SignIn makes visitors of a site sign in first.
type SignIn struct {
	ProviderID string `json:"providerId"`
	// Groups may enter; empty means everybody who can sign in.
	Groups []string `json:"groups,omitempty"`
}

func (p IdentityProvider) validate(k checker) {
	k.check(p.Issuer != "", "issuer", "enter the address of the provider")
	k.check(p.ClientID != "" && !strings.ContainsAny(p.ClientID, " %\r\n\t\x00"), "clientId", "enter the client ID that the provider gave to F12")
	for _, a := range []struct{ field, what, url string }{
		{"authorizationUrl", "sign-in address", p.AuthorizationURL}, {"tokenUrl", "token address", p.TokenURL},
		{"keysUrl", "address of the keys", p.KeysURL}, {"logoutUrl", "sign-out address", p.LogoutURL}} {
		k.check(a.url == "" && a.field == "logoutUrl" || secureURL(a.url), a.field, "the %s must be a full https:// address", a.what)
	}
	for _, s := range p.Scopes {
		k.check(s != "" && !strings.ContainsAny(s, " \"\\\r\n\t"), "scopes", "%q is not a valid scope", s)
	}
	k.check(p.Groups != "", "groupsClaim", "enter the claim that lists the groups, usually groups")
	k.check(p.CAPEM == "" || x509.NewCertPool().AppendCertsFromPEM([]byte(p.CAPEM)), "caPem", "the CA bundle has no PEM certificate")
}

func secureURL(text string) bool {
	u, err := url.Parse(text)
	return err == nil && u.Scheme == "https" && ValidHost(u.Hostname()) && u.User == nil && u.Fragment == "" && !strings.ContainsAny(text, "\r\n%")
}

func (s *SignIn) validate(k checker, kind string, providers map[string]bool) {
	if s == nil {
		return
	}
	k.check(kind == KindHTTP, "signIn", "sign-in needs a site that F12 decrypts")
	k.check(providers[s.ProviderID], "signIn", "choose where visitors sign in")
	k.check(!slices.Contains(s.Groups, ""), "signIn", "a group needs a name")
}

// TokenPool is where Envoy exchanges codes for tokens. The underscore keeps the ID apart from those of real pools.
func TokenPool(provider string) string { return "idp_token_" + provider }

// KeysPool is where the keys of a provider come from, which can be another server.
func KeysPool(provider string) string { return "idp_keys_" + provider }

func (p IdentityProvider) backend(id, address string) Pool {
	u, err := url.Parse(address)
	if err != nil {
		return Pool{ID: id} // cannot happen after Validate
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		port = 443
	}
	return Pool{ID: id, Name: p.Name, Algorithm: "round_robin", UpstreamTLS: UpstreamTLS{Enabled: true, Verify: true, CAPEM: p.CAPEM},
		Members: []Member{{Address: u.Hostname(), Port: port, Weight: 1, State: MemberEnabled}}}
}

// SignsInWith tells whether a site uses the provider.
func (c *Config) SignsInWith(provider string) bool {
	return slices.ContainsFunc(c.Sites, func(s Site) bool { return s.SignIn != nil && s.SignIn.ProviderID == provider })
}

// Backends returns every server that Envoy connects to: the pools, and the providers in use.
func (c *Config) Backends() []Pool {
	out := slices.Clone(c.Pools)
	for _, p := range c.Identity {
		if c.SignsInWith(p.ID) {
			out = append(out, p.backend(TokenPool(p.ID), p.TokenURL), p.backend(KeysPool(p.ID), p.KeysURL))
		}
	}
	return out
}
