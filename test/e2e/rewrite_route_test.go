package e2e

// The hostname a visitor used decides the site. Rewriting it for the backend must not change that.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestRewriteKeepsTheChosenSite(t *testing.T) {
	r := start(t)
	r.put("pools", "app", pool("app", member(t, named(t, "app"))))
	r.put("pools", "other", pool("other", member(t, named(t, "other"))))
	rewrite := func(id, from, to string) {
		r.put("rewrites", id, model.RewriteProfile{ID: id, Name: id, Match: from, To: to})
		s := site(id, from, "app")
		s.RewriteID = id
		r.put("sites", id, s)
	}
	rewrite("plain", "photos.home.test", "photos.internal.test") // no site has the backend's name
	rewrite("clash", "lab.home.test", "shared.home.test")        // another site has it
	r.put("sites", "shared", site("shared", "shared.home.test", "other"))
	r.commit()
	for host, want := range map[string]string{"photos.home.test": "app", "lab.home.test": "app", "shared.home.test": "other"} {
		res, body := r.get(r.url(host, "/"))
		if res.StatusCode != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d %q, want an answer from %q", host, res.StatusCode, body, want)
		}
	}
}
