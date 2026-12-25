package e2e

// Which requests a rule applies to, and which networks may use it.

import (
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
