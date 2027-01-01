package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/oidc/oidctest"
	"github.com/roobir/f12/internal/store"
)

// withProvider sets up sign-in for administrators with a provider.
func withProvider(t *testing.T) (*rig, *oidctest.Provider) {
	r := newRig(t)
	r.setUp()
	p := oidctest.New(t)
	body, err := json.Marshal(p.Model())
	if err != nil {
		t.Fatal(err)
	}
	r.expect(200, "PUT", "/api/v1/draft", `[{"kind":"identity","id":"p","version":0,"body":`+string(body)+`}]`)
	settings := `{"providerId":"p","address":"` + r.server.URL + `/users","roles":{"operator":["netops"],"admin":["bosses"]}}`
	if code, out, _ := r.call(r.client, "PUT", "/api/v1/admin-sign-in", settings); code != 422 || !strings.Contains(out, "client secret") {
		t.Fatalf("without a client secret: %d %s", code, out)
	}
	if err := r.store.SetClientSecret(t.Context(), store.ClientSecret{Provider: "p", TokenURL: p.Model().TokenURL, Secret: oidctest.Secret}); err != nil {
		t.Fatal(err)
	}
	r.expect(204, "PUT", "/api/v1/admin-sign-in", settings)
	return r, p
}

// enter goes to the provider and back, and returns where the browser ends up.
func (r *rig) enter(c *http.Client, p *oidctest.Provider) string {
	r.t.Helper()
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	code, _, h := r.call(c, "GET", startPath, "")
	if code != http.StatusSeeOther {
		r.t.Fatalf("start: %d", code)
	}
	state, answer := p.SignIn(r.t, h.Get("Location"))
	_, _, h = r.call(c, "GET", callbackPath+"?"+url.Values{"state": {state}, "code": {answer}}.Encode(), "")
	return h.Get("Location")
}

func TestSignInWithProvider(t *testing.T) {
	r, p := withProvider(t)
	if _, out, _ := r.call(r.browser(), "GET", "/api/v1/session/provider", ""); !strings.Contains(out, `"start":"`+r.server.URL+startPath+`"`) {
		t.Error(out)
	}
	c := r.browser()
	if to := r.enter(c, p); to != "/" {
		t.Fatalf("ended at %s", to)
	}
	me := func() (u store.User) {
		_, out, _ := r.call(c, "GET", "/api/v1/me", "")
		if err := json.Unmarshal([]byte(out), &u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	first := me()
	if first.Name != "anna" || first.Role != "operator" || !first.External {
		t.Errorf("%+v", first)
	}
	p.Claims = map[string]any{"groups": []string{"bosses", "netops"}, "preferred_username": "Renamed"}
	r.enter(c, p)
	if second := me(); second.ID != first.ID || second.Name != "anna" || second.Role != "admin" {
		t.Errorf("the role follows the groups and the account stays: %+v", second)
	}
	for _, change := range []struct{ method, path, body string }{
		{"PUT", "/role", `{"role":"reader"}`}, {"POST", "/password", ""}, {"DELETE", "/second-factor", ""}} {
		if code, _, _ := r.call(r.client, change.method, "/api/v1/users/"+first.ID+change.path, change.body); code != 409 {
			t.Errorf("%s of an external account: %d", change.path, code)
		}
	}
	if code, out, _ := r.call(c, "DELETE", "/api/v1/users/"+r.userID("admin"), ""); code != 409 {
		t.Errorf("the last administrator with a password was deleted: %d %s", code, out)
	}
	r.expect(204, "DELETE", "/api/v1/admin-sign-in", "")
	if code, _, _ := r.call(c, "GET", "/api/v1/me", ""); code != 401 {
		t.Errorf("a session outlived its provider: %d", code)
	}
}

func TestWhoMayNotEnter(t *testing.T) {
	r, p := withProvider(t)
	p.Claims = map[string]any{"groups": []string{"guests"}}
	c := r.browser()
	if to := r.enter(c, p); to != "/?signin=groups" {
		t.Errorf("without a group: %s", to)
	}
	if code, _, _ := r.call(c, "GET", "/api/v1/me", ""); code != 401 {
		t.Errorf("without a group: %d", code)
	}
	p.Claims = nil
	c.CheckRedirect = nil
	other := r.browser()
	other.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if _, _, h := r.call(other, "GET", callbackPath+"?state=x&code=y", ""); h.Get("Location") != "/?signin=failed" {
		t.Errorf("without having started: %s", h.Get("Location"))
	}
	if users, err := r.store.Users(t.Context()); err != nil || len(users) != 1 {
		t.Errorf("an account was made: %+v %v", users, err)
	}
}

func TestExternalNamesDoNotTakeOver(t *testing.T) {
	r, p := withProvider(t)
	p.Claims = map[string]any{"preferred_username": "Admin"} // as the first user
	c := r.browser()
	r.enter(c, p)
	if _, out, _ := r.call(c, "GET", "/api/v1/me", ""); !strings.Contains(out, `"name":"admin@127.0.0.1"`) {
		t.Error(out)
	}
}

func TestAccountNames(t *testing.T) {
	for name, want := range map[string]string{"Anna B": "anna-b", "@@": "user", "": "user", "ä.x": "x", strings.Repeat("a", 80): strings.Repeat("a", 64)} {
		names := accountNames(name, "https://id.example.com/realm")
		if names[0] != want {
			t.Errorf("%q: %q", name, names[0])
		}
		for _, n := range names {
			if !validName.MatchString(n) {
				t.Errorf("%q is no valid name", n)
			}
		}
	}
}

func TestAdminSignInSettings(t *testing.T) {
	r, p := withProvider(t)
	m := p.Model()
	seen, _ := json.Marshal(map[string]string{"issuer": m.Issuer, "clientId": m.ClientID, "groupsClaim": m.Groups, "caPem": m.CAPEM})
	body := `{"providerId":"p","address":"https://f12.test","roles":{"admin":["bosses"]},"seen":` + string(seen) + `}`
	r.expect(204, "PUT", "/api/v1/admin-sign-in", body)
	if code, out, _ := r.call(r.client, "PUT", "/api/v1/admin-sign-in", strings.Replace(body, `"clientId":"`+m.ClientID, `"clientId":"another`, 1)); code != 409 || !strings.Contains(out, "look at it again") {
		t.Errorf("a provider that changed meanwhile: %d %s", code, out)
	}
	for _, body := range []string{
		`{"providerId":"none","address":"https://f12.test","roles":{"admin":["a"]}}`, `{"providerId":"p","address":"http://f12.test","roles":{"admin":["a"]}}`,
		`{"providerId":"p","address":"https://f12.test","roles":{"admin":[]}}`, `{"providerId":"p","address":"https://f12.test","roles":{"admin":[""]}}`} {
		if code, _, _ := r.call(r.client, "PUT", "/api/v1/admin-sign-in", body); code != 422 {
			t.Errorf("%s: %d", body, code)
		}
	}
}
