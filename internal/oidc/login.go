package oidc

// Signing somebody in to F12 itself: the authorization code flow with PKCE. (Visitors of the sites sign
// in through the proxy instead.)

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"crypto/sha256"

	"github.com/roobir/f12/internal/model"
)

// Login is F12 as a client of a provider.
type Login struct {
	Provider model.IdentityProvider
	Secret   string
	Redirect string // where the provider sends people back to
}

// Flow is what a browser keeps between leaving for the provider and coming back.
type Flow struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

// NewFlow makes one from random values.
func NewFlow() Flow {
	return Flow{State: random(), Nonce: random(), Verifier: random()}
}

func random() string {
	b := make([]byte, 32)
	rand.Read(b) // never fails, see its documentation
	return base64.RawURLEncoding.EncodeToString(b)
}

// Address is where the provider asks who somebody is.
func (l Login) Address(f Flow) (string, error) {
	u, err := url.Parse(l.Provider.AuthorizationURL)
	if err != nil {
		return "", err
	}
	challenge := sha256.Sum256([]byte(f.Verifier))
	q := u.Query()
	for name, value := range map[string]string{
		"response_type": "code", "client_id": l.Provider.ClientID, "redirect_uri": l.Redirect,
		"scope": strings.Join(append([]string{"openid"}, l.Provider.Scopes...), " "), "state": f.State, "nonce": f.Nonce,
		"code_challenge": base64.RawURLEncoding.EncodeToString(challenge[:]), "code_challenge_method": "S256",
	} {
		q.Set(name, value)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Finish trades the code that somebody came back with for who they are.
func (l Login) Finish(ctx context.Context, f Flow, state, code string) (*Person, error) {
	if f.State == "" || subtle.ConstantTimeCompare([]byte(f.State), []byte(state)) != 1 {
		return nil, errors.New("the answer belongs to another sign-in")
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	client, err := client(l.Provider.CAPEM)
	if err != nil {
		return nil, err
	}
	defer client.CloseIdleConnections()
	token, err := l.trade(ctx, client, f, code)
	if err != nil {
		return nil, err
	}
	keys, err := l.keys(ctx, client)
	if err != nil {
		return nil, err
	}
	return l.check(token, keys, f.Nonce)
}

func (l Login) trade(ctx context.Context, client *http.Client, f Flow, code string) (string, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {l.Redirect}, "code_verifier": {f.Verifier}}
	if !l.Provider.BasicAuth {
		form.Set("client_id", l.Provider.ClientID)
		form.Set("client_secret", l.Secret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.Provider.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if l.Provider.BasicAuth { // the standard wants both parts encoded first
		req.SetBasicAuth(url.QueryEscape(l.Provider.ClientID), url.QueryEscape(l.Secret))
	}
	var answer struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	status, err := fetch(client, req, &answer)
	if err != nil {
		return "", fmt.Errorf("token request: %w", err)
	}
	if status != http.StatusOK || answer.IDToken == "" {
		return "", fmt.Errorf("the provider gave no ID token (status %d, %.64q)", status, answer.Error)
	}
	return answer.IDToken, nil
}

// fetch reads an answer in JSON, also one that reports an error.
func fetch(client *http.Client, req *http.Request, into any) (status int, err error) {
	res, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("the provider did not answer: %w", err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(io.LimitReader(res.Body, maxSize)).Decode(into); err != nil && res.StatusCode == http.StatusOK {
		return 0, errors.New("the provider's answer is not JSON")
	}
	return res.StatusCode, nil
}
