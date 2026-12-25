package e2e

// size-exception: every case needs the same site and provider.

// Sign-in for visitors, with the attacks that people try on it.

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// showHeaders is an app that answers with what it received.
func showHeaders(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(r.Header) }

func private(t *testing.T) (*rig, *provider) {
	r := start(t)
	return r, r.protect()
}

// protect sets up a site that only administrators may enter, except for one path, and a public one.
func (r *rig) protect() *provider {
	t := r.t
	p := newProvider(t)
	backend := httptest.NewServer(http.HandlerFunc(showHeaders))
	t.Cleanup(backend.Close)
	r.put("pools", "p", pool("p", member(t, backend)))
	r.put("identity", "idp", p.settings())
	if err := r.store.SetClientSecret(t.Context(), store.ClientSecret{Provider: "idp", TokenURL: p.settings().TokenURL, Secret: clientSecret}); err != nil {
		t.Fatal(err)
	}
	s := site("s", "x.test", "p")
	s.AllowHTTP = true // must not matter
	s.SignIn = &model.SignIn{ProviderID: "idp", Groups: []string{"admins"}}
	s.Rules = []model.Rule{{Name: "hook", PathKind: "prefix", Path: "/hook", Action: "pool", PoolID: "p", Open: true}}
	if r.filters() {
		s.WAF.Mode = model.WAFBlock
	}
	r.put("sites", "s", s)
	r.put("sites", "public", site("public", "public.test", "p"))
	r.commit()
	return p
}

func received(t *testing.T, body string) http.Header {
	t.Helper()
	h := http.Header{}
	if err := json.Unmarshal([]byte(body), &h); err != nil {
		t.Fatalf("not from the app: %q", body)
	}
	return h
}

func TestSignIn(t *testing.T) {
	r, p := private(t)
	b := r.browser()
	res, body := b.open(r.url("x.test", "/page?a=1&b=2"))
	if res.StatusCode != 200 || res.Request.URL.String() != r.url("x.test", "/page?a=1&b=2") {
		t.Fatalf("%d at %s: %s", res.StatusCode, res.Request.URL, body)
	}
	for name, want := range map[string]string{"User": "u1", "Preferred-Username": "ada", "Email": "ada@example.test", "Groups": `["staff","admins"]`} {
		if got := received(t, body).Get("X-Auth-Request-" + name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	at, _ := url.Parse(r.url("x.test", "/"))
	b.Jar.SetCookies(at, []*http.Cookie{{Name: "theirs", Value: "kept", Path: "/"}})
	_, body = b.open(r.url("x.test", "/"), "X-Auth-Request-User", "root", "X_Auth_Request_User", "root", "Remote-User", "root", "X-Webauth-User", "root", "X-F12-Id-Token", jwt(p.key, map[string]any{"sub": "root"}))
	for name, values := range received(t, body) {
		all := strings.Join(values, " ")
		if strings.Contains(all, "root") || strings.HasPrefix(name, "X-F12") || name == "Authorization" || strings.Contains(all, "__Host-f12") {
			t.Errorf("the app received %s: %.80s", name, all)
		}
	}
	if got := received(t, body).Get("Cookie"); got != "theirs=kept" {
		t.Errorf("cookies for the app: %.80q", got)
	}
	p.Close()
	if res, _ := b.open(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("while the provider is away: %d", res.StatusCode)
	}
}

func TestSignInKeepsOthersOut(t *testing.T) {
	r, p := private(t)
	forged := jwt(p.key, map[string]any{"iss": p.URL, "aud": clientID, "sub": "root", "groups": []string{"admins"}})
	for what, headers := range map[string][]string{
		"nothing": nil, "a made-up token": {"X-F12-Id-Token", forged, "Authorization", "Bearer " + forged},
		"made-up cookies": {"Cookie", "__Host-f12-session=x; __Host-f12-expires=4102444800; __Host-f12-id=" + forged + "; __Host-f12-access=x"},
	} {
		if res, body := r.get(r.url("x.test", "/"), headers...); res.StatusCode != 302 || !strings.HasPrefix(res.Header.Get("Location"), p.URL+"/authorize?") {
			t.Errorf("with %s: %d %.80s", what, res.StatusCode, body)
		}
	}
	if res, _ := r.get(r.url("x.test", "/"), "Sec-Fetch-Mode", "cors"); res.StatusCode != 401 {
		t.Errorf("a script: %d", res.StatusCode)
	}
	if res, _ := r.get("http://x.test:" + strconv.Itoa(r.http)); res.StatusCode != 308 {
		t.Errorf("without TLS: %d", res.StatusCode)
	}
	for _, path := range []string{"/.f12/callback?code=the-code&state=x", "/.f12/callback", "/.f12/other"} {
		if res, body := r.get(r.url("x.test", path)); res.StatusCode == 200 || strings.Contains(body, "Accept-Encoding") {
			t.Errorf("%s: %d %.80s", path, res.StatusCode, body)
		}
	}
	for what, claims := range map[string]map[string]any{
		"another group": {"groups": []string{"staff"}}, "no groups": {"groups": nil}, "a similar group": {"groups": []string{"admins2", "Admins"}},
		"a token for another app": {"groups": []string{"admins"}, "aud": "other"}, "a token of another provider": {"aud": clientID, "iss": "https://other.test"},
	} {
		p.next(claims)
		if res, body := r.browser().open(r.url("x.test", "/")); res.StatusCode != 403 && res.StatusCode != 401 {
			t.Errorf("%s: %d %.80s", what, res.StatusCode, body)
		}
	}
	real := p.key
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	p.next(map[string]any{"iss": p.URL, "aud": clientID, "groups": []string{"admins"}})
	p.sign(other)
	if res, body := r.browser().open(r.url("x.test", "/")); res.StatusCode != 401 {
		t.Errorf("a token with a wrong signature: %d %.80s", res.StatusCode, body)
	}
	p.sign(real)
	p.next(map[string]any{"exp": time.Now().Unix() - 300, "iss": p.URL, "aud": []string{"other", clientID}, "groups": "admins"})
	if res, _ := r.browser().open(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("a short ID token, a list of audiences and a single group: %d", res.StatusCode)
	}
}

func TestSignInOpenPathsAndSignOut(t *testing.T) {
	r, _ := private(t)
	for _, u := range []string{r.url("x.test", "/hook/1"), r.url("public.test", "/")} {
		res, body := r.get(u, "X-Auth-Request-User", "root", "X-F12-Id-Token", "x")
		if h := received(t, body); res.StatusCode != 200 || h.Get("X-Auth-Request-User") != "" || h.Get("X-F12-Id-Token") != "" {
			t.Errorf("%s: %d %s", u, res.StatusCode, body)
		}
	}
	if _, body := r.get(r.url("x.test", "/hook"), "Remote-User", "root", "X-Auth-User", "root"); strings.Contains(body, "root") {
		t.Errorf("an open path passes a made-up name: %s", body)
	}
	for _, path := range []string{"/hook/../admin", "/hook/%2e%2e/admin", "/hook/..%2fadmin", "/hook/..%5cadmin", "/hook//../../admin", "/hook/..;/admin", "/hook/%252e%252e%252fadmin", "/hooks", "/HOOK"} {
		if res, body := r.get(r.url("x.test", path)); res.StatusCode == 200 {
			t.Errorf("%s got around the sign-in: %s", path, body)
		}
	}
	b := r.browser()
	if res, _ := b.open(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Fatalf("signing in: %d", res.StatusCode)
	}
	if res, body := b.open(r.url("x.test", "/.f12/sign-out")); body != "signed out" {
		t.Errorf("signing out: %d %s", res.StatusCode, body)
	}
	b.CheckRedirect = r.client().CheckRedirect
	if res, _ := b.open(r.url("x.test", "/")); res.StatusCode != 302 {
		t.Errorf("after signing out: %d", res.StatusCode)
	}
}

func TestSignInNeedsItsSecret(t *testing.T) {
	r, p := private(t)
	moved := p.settings()
	moved.TokenURL = "https://attacker.example/token"
	r.put("identity", "idp", moved)
	if _, err := r.ctl.Commit(t.Context(), "test", ""); err == nil || !strings.Contains(err.Error(), "client secret") {
		t.Errorf("publishing with another token address: %v", err)
	}
	if res, _ := r.browser().open(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("the settings in use: %d", res.StatusCode)
	}
}

func TestSessionsStayOnTheirSite(t *testing.T) {
	r, _ := private(t)
	other := site("other", "other.test", "p")
	other.SignIn = &model.SignIn{ProviderID: "idp"} // everybody may enter here, after signing in
	r.put("sites", "other", other)
	r.commit()
	b := r.browser()
	b.open(r.url("x.test", "/"))
	at, _ := url.Parse(r.url("x.test", "/"))
	stolen := []string{}
	for _, c := range b.Jar.Cookies(at) {
		stolen = append(stolen, c.Name+"="+c.Value)
	}
	cookie := strings.Join(stolen, "; ")
	if res, _ := r.get(r.url("x.test", "/"), "Cookie", cookie); res.StatusCode != 200 {
		t.Fatalf("on its own site: %d", res.StatusCode)
	}
	if res, _ := r.get(r.url("other.test", "/"), "Cookie", cookie); res.StatusCode != 302 {
		t.Errorf("on another site: %d", res.StatusCode)
	}
}

func TestSignInOnAnotherHost(t *testing.T) {
	r := startRig(t, true)
	defer r.startAgent()()
	r.hostIs(hosts.Current)
	r.protect()
	b := r.browser()
	res, body := b.open(r.url("x.test", "/"))
	if res.StatusCode != 200 || received(t, body).Get("X-Auth-Request-User") != "u1" {
		t.Fatalf("%d %s", res.StatusCode, body)
	}
	r.controlDown()
	if res, _ := b.open(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("without the control plane: %d", res.StatusCode)
	}
}
