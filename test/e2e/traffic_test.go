package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func named(t *testing.T, name string) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s xff=%s x=%s", name, r.URL.RequestURI(), strings.Join(r.Header.Values("X-Forwarded-For"), ","), r.Header.Get("X-Added"))
	}))
	t.Cleanup(s.Close)
	return s
}

func (r *rig) who(host string, headers ...string) string {
	r.t.Helper()
	res, body := r.get(r.url(host, "/"), headers...)
	if res.StatusCode != 200 {
		return fmt.Sprint(res.StatusCode)
	}
	return strings.Fields(body)[0]
}

func TestRules(t *testing.T) {
	r := start(t)
	r.put("pools", "main", pool("main", member(t, named(t, "main"))))
	r.put("pools", "api", pool("api", member(t, named(t, "api"))))
	s := site("s", "x.test", "main")
	s.AllowFrom = []string{"127.0.0.0/8"}
	s.Rules = []model.Rule{
		{Name: "api", PathKind: "prefix", Path: "/api", Action: "pool", PoolID: "api", PathRewrite: "/", SetHeaders: map[string]string{"X-Added": "100%"}},
		{Name: "re", PathKind: "regex", Path: "^/v([0-9]+)/(.*)$", Action: "pool", PoolID: "api", PathRewrite: "/$2?v=$1"},
		{Name: "old", PathKind: "exact", Path: "/old", Action: "redirect", RedirectTo: "https://new.test/a"},
		{Name: "admin", PathKind: "prefix", Path: "/admin", Action: "pool", PoolID: "main", AllowFrom: []string{"10.0.0.0/8"}},
		{Name: "no", PathKind: "prefix", Path: "/private", Action: "deny"},
	}
	r.put("sites", "s", s)
	r.commit()
	for path, want := range map[string]string{"/": "main /", "/api/x?q=1": "api /x?q=1", "/api": "api /", "/apix": "main /apix",
		"/v2/users": "api /users?v=2", "/admin": "403", "/admin/x": "403", "/administrator": "main /administrator", "/private/x": "403"} {
		res, body := r.get(r.url("x.test", path))
		got := fmt.Sprint(res.StatusCode)
		if res.StatusCode == 200 {
			got = strings.Join(strings.Fields(body)[:2], " ")
		}
		if got != want {
			t.Errorf("%s gave %q, want %q", path, got, want)
		}
		if strings.HasPrefix(path, "/api/") && !strings.HasSuffix(body, "x=100%") {
			t.Errorf("header not added: %q", body)
		}
	}
	if res, _ := r.get(r.url("x.test", "/old")); res.StatusCode != 302 || res.Header.Get("Location") != "https://new.test/a" {
		t.Errorf("redirect gave %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	if res, _ := r.get(r.url("nobody.test", "/")); res.StatusCode != 404 {
		t.Errorf("unknown host gave %d", res.StatusCode)
	}
	res, _ := r.get(fmt.Sprintf("http://x.test:%d/p?q=1", r.http))
	if want := r.url("x.test", "/p?q=1"); res.StatusCode != 308 || res.Header.Get("Location") != want {
		t.Errorf("plain HTTP gave %d %q, want %q", res.StatusCode, res.Header.Get("Location"), want)
	}
}

func TestTrustedProxy(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	s := site("s", "x.test", "p")
	r.put("sites", "s", s)
	r.commit()
	if _, body := r.get(r.url("x.test", "/"), "X-Forwarded-For", "203.0.113.9"); !strings.Contains(body, "xff=127.0.0.1 ") {
		t.Errorf("untrusted client chose its own address: %s", body)
	}
	r.put("settings", "settings", model.Settings{TrustedProxies: []string{"127.0.0.1/32"}, PublicHTTPSPort: r.https})
	s.AllowFrom = []string{"203.0.113.0/24"}
	r.put("sites", "s", s)
	r.commit()
	// The visitor adds a fake first hop; the trusted proxy appends the real address.
	if _, body := r.get(r.url("x.test", "/"), "X-Forwarded-For", "10.0.0.1, 203.0.113.9"); !strings.Contains(body, "xff=203.0.113.9 ") {
		t.Errorf("visitor address not taken from the trusted proxy: %s", body)
	}
	if res, _ := r.get(r.url("x.test", "/"), "X-Forwarded-For", "203.0.113.9, 198.51.100.1"); res.StatusCode != 403 {
		t.Errorf("visitor bypassed the allow list with a fake hop: %d", res.StatusCode)
	}
}
