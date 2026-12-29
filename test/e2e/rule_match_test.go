package e2e

// Which requests a rule applies to, and which networks may use it.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestRuleMatches(t *testing.T) {
	r := start(t)
	r.put("pools", "app", pool("app", member(t, named(t, "app"))))
	s := site("app", "app.home.test", "app")
	s.AllowFrom = []string{"127.0.0.0/8"}
	s.Rules = []model.Rule{
		{Name: "any value", PathKind: "prefix", Path: "/", HeaderName: "X-Debug", Action: "deny"},
		{Name: "elsewhere only", PathKind: "prefix", Path: "/old", AllowFrom: []string{"192.0.2.0/24"}, Action: "redirect", RedirectTo: "/new"},
	}
	r.put("sites", "app", s)
	r.commit()
	for _, c := range []struct {
		path   string
		header []string
		want   int
	}{{"/", nil, 200}, {"/", []string{"X-Debug", "yes"}, 403}, {"/old", nil, 403}, {"/group%2Fname", nil, 200}, {"/x/..%2fold", nil, 400}, {"/?next=/..%2f", nil, 200}} {
		if res, _ := r.get(r.url("app.home.test", c.path), c.header...); res.StatusCode != c.want {
			t.Errorf("%s with %q: %d, want %d", c.path, c.header, res.StatusCode, c.want)
		}
	}
}

// Many apps read these addresses as /admin/users. A rule that keeps people out has to see that too.
func TestRulesThatProtectCannotBeAvoided(t *testing.T) {
	r := start(t)
	r.put("pools", "app", pool("app", member(t, named(t, "app"))))
	s := site("app", "app.home.test", "app")
	s.Rules = []model.Rule{
		{Name: "nobody", PathKind: "prefix", Path: "/admin", Action: "deny"},
		{Name: "exactly", PathKind: "exact", Path: "/setup/run", Action: "deny"},
		{Name: "elsewhere only", PathKind: "prefix", Path: "/api/keys/", AllowFrom: []string{"192.0.2.0/24"}, Action: "pool", PoolID: "app"},
		{Name: "long", PathKind: "prefix", Path: "/a-very-long-folder-name/.with+signs(1)/another-long-folder/and/one/more/", Action: "deny"},
	}
	r.put("sites", "app", s)
	r.commit()
	for path, want := range map[string]int{
		"/a-very-long-folder-name/.with+signs(1)/another-long-folder/and/one/more/x": 403, "//a-very-long-folder-name/.with+signs(1)/another-long-folder/and//one/more/x": 403,
		"//a-very-long-folder-name/.with+signs(1)/another-long-folder/and/one": 200, "/admin%3bx=1/users": 403, "/admin//": 403, "/x//admin": 200, "/api/x//keys/1": 200,
		"/%2Fgroup%2Fadmin": 200, "/Admin": 403, "/ADMIN/users": 403, "//Admin/x": 403, "/Setup/Run": 403, "/setup/run%2f": 403, "/setup//run/": 403,
		"/API/Keys/1": 403, "/admin%20docs/item%2F1": 200, "/api%20keys/item%2F1": 200, "/x/..;/admin": 403, "/x/..;/y": 200, "/Administrator": 200, "/setup/run%2fx": 200, "/x?y=//admin": 200, "/setup/x//run": 200, "/api//keys": 200, "/;y/administrator": 200,
		"/admin": 403, "/admin/users": 403, "//admin/users": 403, "/admin//users": 403, "/%61dmin/users": 403, "/admin%2Fusers": 403, "/%2fadmin": 403,
		"/admin%252fusers": 403, "/admin;x=1/users": 403, "/admin%5Cusers": 403, "/admin?x": 403,
		"/;/admin": 403, "/;x=1/admin/users": 403, "/.%2fadmin": 403, "/%2e%2Fadmin": 403, "/admin/.;/users": 403,
		"/setup/run": 403, "/setup//run": 403, "/setup%2frun": 403, "/setup/run;x": 403,
		"/api/keys/1": 403, "/api//keys/1": 403, "/api%2Fkeys%2F1": 403,
		// These are other addresses.
		"/administrator": 200, "/x/admin": 200, "/setup/runner": 200, "/setup/run/x": 200, "/api/keys": 200, "/group%2Fname": 200, "/x//y": 200, "/admin-guide": 200,
	} {
		if res, _ := r.get(r.url("app.home.test", path)); res.StatusCode != want {
			t.Errorf("%s: %d, want %d", path, res.StatusCode, want)
		}
	}
}

func TestRulesThatProtectStillRewrite(t *testing.T) {
	r := start(t)
	r.put("pools", "app", pool("app", member(t, named(t, "app"))))
	here := []string{"127.0.0.0/8"}
	s := site("app", "app.home.test", "app")
	s.Rules = []model.Rule{
		{Name: "folder", PathKind: "prefix", Path: "/in", AllowFrom: here, Action: "pool", PoolID: "app", PathRewrite: "/"},
		{Name: "below", PathKind: "prefix", Path: "/old/", AllowFrom: here, Action: "pool", PoolID: "app", PathRewrite: "/v2/"},
		{Name: "one", PathKind: "exact", Path: "/one", AllowFrom: here, Action: "pool", PoolID: "app", PathRewrite: "/two"},
	}
	r.put("sites", "app", s)
	r.commit()
	for path, want := range map[string]string{
		"/in": "/", "/in/a/b?c=/d": "/a/b?c=/d", "/in/a%2Fb//c;d": "/a%2Fb//c;d", "/inside": "/inside", "/old/a/b": "/v2/a/b",
		"/one": "/two", "/one?q=1": "/two?q=1",
	} {
		if _, body := r.get(r.url("app.home.test", path)); !strings.HasPrefix(body, "app "+want+" ") {
			t.Errorf("%s: %q, want %s", path, body, want)
		}
	}
	if res, _ := r.get(r.url("app.home.test", "//in/a")); res.StatusCode != 400 {
		t.Errorf("another spelling of a rule with a rewrite: %d", res.StatusCode)
	}
}

// Envoy refuses expressions that are too long, and with that the whole configuration. K and S take the most room, as they
// have a third form besides the capital. Every way to end a rule has an expression of its own.
func TestRulesWithTheLongestExpressionsPublish(t *testing.T) {
	r := start(t)
	r.put("pools", "app", pool("app", member(t, named(t, "app"))))
	s := site("app", "app.home.test", "app")
	for _, path := range []string{"/skskskskskss/kskskskskskskskk", "/skskskskskss/kskskskskskskskk/", "/skskskskskss/kskskskskskskskk/skskskskskks/ksksksksksks", "/skskskskskss", "/skskskskskss/", "/skskskskskskskskskskss/kskskskskskskskskskskskskk/x/"} {
		for _, kind := range []string{"prefix", "exact"} {
			s.Rules = append(s.Rules, model.Rule{Name: kind + path, PathKind: kind, Path: path, Action: "deny"})
		}
	}
	r.put("sites", "app", s)
	r.commit()
	if res, _ := r.get(r.url("app.home.test", "//SKSKSKSKSKSS//x")); res.StatusCode != 403 {
		t.Errorf("%d, want 403", res.StatusCode)
	}
}
