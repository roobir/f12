// Package oidc looks up how to sign in with an OpenID Connect provider.
package oidc

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	wellKnown = "/.well-known/openid-configuration"
	maxSize   = 256 << 10
	patience  = 10 * time.Second
)

// Found is what a provider says about itself, as far as F12 needs it.
type Found struct {
	Issuer           string   `json:"issuer"`
	AuthorizationURL string   `json:"authorizationUrl"`
	TokenURL         string   `json:"tokenUrl"`
	KeysURL          string   `json:"keysUrl"`
	LogoutURL        string   `json:"logoutUrl"`
	BasicAuth        bool     `json:"basicAuth"`
	Scopes           []string `json:"scopes"` // of those that F12 has a use for
}

// useful scopes give a name, an address and groups. Not every provider knows all of them.
var useful = []string{"profile", "email", "groups"}

// Discover asks a provider. The errors are for the administrator who typed the address.
func Discover(ctx context.Context, issuer, caPEM string) (*Found, error) {
	issuer = strings.TrimSuffix(strings.TrimSpace(issuer), wellKnown)
	if !strings.HasPrefix(issuer, "https://") {
		return nil, errors.New("the address of a provider starts with https://")
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	client, err := client(caPEM)
	if err != nil {
		return nil, err
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(issuer, "/")+wellKnown, nil)
	if err != nil {
		return nil, errors.New("this is not a valid address")
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("the provider did not answer: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the provider answered with status %d; check the address", res.StatusCode)
	}
	return read(io.LimitReader(res.Body, maxSize), issuer)
}

func client(caPEM string) (*http.Client, error) {
	config := &tls.Config{MinVersion: tls.VersionTLS12}
	if caPEM != "" {
		config.RootCAs = x509.NewCertPool()
		if !config.RootCAs.AppendCertsFromPEM([]byte(caPEM)) {
			return nil, errors.New("the CA bundle has no PEM certificate")
		}
	}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: config, Proxy: http.ProxyFromEnvironment},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

func read(r io.Reader, issuer string) (*Found, error) {
	var d struct {
		Issuer string   `json:"issuer"`
		Auth   string   `json:"authorization_endpoint"`
		Token  string   `json:"token_endpoint"`
		Keys   string   `json:"jwks_uri"`
		Logout string   `json:"end_session_endpoint"`
		Scopes []string `json:"scopes_supported"`
		Ways   []string `json:"token_endpoint_auth_methods_supported"`
	}
	if err := json.NewDecoder(r).Decode(&d); err != nil || d.Issuer == "" || d.Auth == "" || d.Token == "" || d.Keys == "" {
		return nil, errors.New("there is no OpenID Connect provider at this address")
	}
	if strings.TrimSuffix(d.Issuer, "/") != strings.TrimSuffix(issuer, "/") {
		return nil, fmt.Errorf("the provider calls itself %q; enter that address", d.Issuer)
	}
	for _, address := range []string{d.Auth, d.Token, d.Keys, cmp.Or(d.Logout, d.Auth)} {
		if u, err := url.Parse(address); err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, fmt.Errorf("the provider names an address without https://: %.200q", address) // codes and secrets go there
		}
	}
	f := &Found{Issuer: d.Issuer, AuthorizationURL: d.Auth, TokenURL: d.Token, KeysURL: d.Keys, LogoutURL: d.Logout, Scopes: []string{},
		BasicAuth: !slices.Contains(d.Ways, "client_secret_post")} // the header is the default in the standard
	for _, s := range useful {
		if len(d.Scopes) == 0 && s != "groups" || slices.Contains(d.Scopes, s) {
			f.Scopes = append(f.Scopes, s)
		}
	}
	return f, nil
}
