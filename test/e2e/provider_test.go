package e2e

// A pretend identity provider, and a browser that signs in with it.

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/roobir/f12/internal/model"
)

const clientID, clientSecret = "f12-test", "only for this test: &=+ %"

type provider struct {
	*httptest.Server
	mu        sync.Mutex
	claims    map[string]any // of whoever signs in next
	challenge string
	redirect  string
	key       *rsa.PrivateKey
}

func newProvider(t *testing.T) *provider {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p := &provider{key: key, claims: map[string]any{"sub": "u1", "preferred_username": "ada", "email": "ada@example.test", "groups": []string{"staff", "admins"}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /authorize", p.authorize)
	mux.HandleFunc("POST /token", p.token)
	mux.HandleFunc("GET /keys", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]string{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "k",
			"n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes())}}})
	})
	mux.HandleFunc("GET /logout", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "signed out") })
	p.Server = httptest.NewTLSServer(mux)
	t.Cleanup(p.Close)
	return p
}

func (p *provider) settings() model.IdentityProvider {
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: p.Certificate().Raw})
	return model.IdentityProvider{ID: "idp", Name: "Test", Issuer: p.URL, ClientID: clientID, AuthorizationURL: p.URL + "/authorize", TokenURL: p.URL + "/token", KeysURL: p.URL + "/keys",
		LogoutURL: p.URL + "/logout", Scopes: []string{"profile", "email", "groups"}, Groups: "groups", CAPEM: string(ca)}
}

func (p *provider) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("client_id") != clientID || q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("scope") != "openid profile email groups" {
		http.Error(w, "bad request: "+r.URL.RawQuery, http.StatusBadRequest)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.challenge, p.redirect = q.Get("code_challenge"), q.Get("redirect_uri")
	http.Redirect(w, r, p.redirect+"?code=the-code&state="+url.QueryEscape(q.Get("state")), http.StatusFound)
}

func (p *provider) token(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
	if r.PostFormValue("client_id") != clientID || r.PostFormValue("client_secret") != clientSecret || r.PostFormValue("code") != "the-code" ||
		r.PostFormValue("redirect_uri") != p.redirect || encode(sum[:]) != p.challenge {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
		return
	}
	claims := map[string]any{"iss": p.URL, "aud": clientID, "exp": 4102444800}
	for k, v := range p.claims {
		claims[k] = v
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"access_token": "opaque", "token_type": "Bearer", "expires_in": 600, "id_token": jwt(p.key, claims)})
}

func (p *provider) next(change map[string]any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range change {
		p.claims[k] = v
	}
}

func (p *provider) sign(key *rsa.PrivateKey) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.key = key
}

var encode = base64.RawURLEncoding.EncodeToString

func jwt(key *rsa.PrivateKey, claims map[string]any) string {
	body, _ := json.Marshal(claims)
	text := encode([]byte(`{"alg":"RS256","typ":"JWT","kid":"k"}`)) + "." + encode(body)
	sum := sha256.Sum256([]byte(text))
	signature, _ := rsa.SignPKCS1v15(nil, key, crypto.SHA256, sum[:])
	return text + "." + encode(signature)
}

type browser struct {
	r *rig
	*http.Client
}

func (r *rig) browser() *browser {
	c := r.client()
	c.Jar, _ = cookiejar.New(nil)
	c.CheckRedirect = nil
	return &browser{r, c}
}

func (b *browser) open(url string, headers ...string) (*http.Response, string) {
	b.r.t.Helper()
	req, _ := http.NewRequestWithContext(b.r.t.Context(), http.MethodGet, url, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header[headers[i]] = []string{headers[i+1]} // keeps underscores and case
	}
	res, err := b.Do(req)
	if err != nil {
		b.r.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res, string(body)
}
