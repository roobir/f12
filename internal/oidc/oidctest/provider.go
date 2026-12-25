// Package oidctest is a small sign-in provider for tests. It lets everybody in.
package oidctest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/roobir/f12/internal/model"
)

// Names of the client that the provider knows.
const (
	ClientID = "f12"
	Secret   = "client secret"
)

// Provider answers with Claims, on top of correct ones.
type Provider struct {
	*httptest.Server
	Claims map[string]any
	// Signer signs instead of the published key, if set.
	Signer *ecdsa.PrivateKey

	key   *ecdsa.PrivateKey
	asked url.Values // the last sign-in
}

// NewKey returns a key for signing.
func NewKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// New starts a provider.
func New(t *testing.T) *Provider {
	t.Helper()
	p := &Provider{key: NewKey(t), Claims: map[string]any{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"issuer": p.URL, "authorization_endpoint": p.URL + "/authorize", "token_endpoint": p.URL + "/token",
			"jwks_uri": p.URL + "/keys", "scopes_supported": []string{"openid", "groups"}})
	})
	mux.HandleFunc("GET /keys", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: p.key.Public(), KeyID: "one", Algorithm: "ES256", Use: "sig"}}})
	})
	mux.HandleFunc("POST /token", p.token)
	p.Server = httptest.NewTLSServer(mux)
	t.Cleanup(p.Close)
	return p
}

// Model is the provider as somebody would set it up in F12.
func (p *Provider) Model() model.IdentityProvider {
	return model.IdentityProvider{ID: "p", Name: "Test", Issuer: p.URL, ClientID: ClientID, AuthorizationURL: p.URL + "/authorize",
		TokenURL: p.URL + "/token", KeysURL: p.URL + "/keys", BasicAuth: true, Scopes: []string{"groups"}, Groups: "groups",
		CAPEM: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: p.Certificate().Raw}))}
}

// SignIn stands for the person at the provider's page. It returns what the browser brings back.
func (p *Provider) SignIn(t *testing.T, address string) (state, code string) {
	t.Helper()
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	p.asked = u.Query()
	return p.asked.Get("state"), "the code"
}

func (p *Provider) token(w http.ResponseWriter, r *http.Request) {
	id, secret, _ := r.BasicAuth()
	challenge := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	if id != ClientID || secret != url.QueryEscape(Secret) || r.FormValue("code") != "the code" || r.FormValue("redirect_uri") != p.asked.Get("redirect_uri") ||
		base64.RawURLEncoding.EncodeToString(challenge[:]) != p.asked.Get("code_challenge") {
		w.WriteHeader(http.StatusBadRequest)
		answer(w, map[string]string{"error": "invalid_grant"})
		return
	}
	claims := map[string]any{"iss": p.URL, "aud": ClientID, "sub": "1234", "nonce": p.asked.Get("nonce"),
		"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(), "preferred_username": "Anna", "groups": []string{"netops"}}
	maps.Copy(claims, p.Claims)
	key := p.key
	if p.Signer != nil {
		key = p.Signer
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: jose.JSONWebKey{Key: key, KeyID: "one"}}, nil)
	if err != nil {
		panic(err) // a mistake in the test
	}
	raw, err := jwt.Signed(signer).Claims(claims).Serialize()
	if err != nil {
		panic(err)
	}
	answer(w, map[string]string{"id_token": raw})
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		panic(err)
	}
}
