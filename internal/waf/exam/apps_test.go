package exam

import (
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestAppsWorkAndStayProtected(t *testing.T) {
	stopped := func(app string) map[string]bool {
		out := map[string]bool{}
		for _, a := range run(t, model.SiteWAF{Mode: model.WAFBlock, App: app}, Options{Brief: true}).Answers {
			out[a.ID] = a.Stopped
			if a.App != "" && a.Stopped {
				t.Errorf("%s: %s is stopped by %v", app, a.ID, a.Rules)
			}
		}
		return out
	}
	other := stopped("")
	for _, a := range model.BuiltInApps() {
		app := a.ID
		got := stopped(app)
		for _, c := range CasesFor("") {
			if c.Attack() && other[c.ID] && !got[c.ID] {
				t.Errorf("%s: the attack %s gets through", app, c.ID)
			}
		}
	}
}

// What an app is allowed must not open a way around the filter.
func TestAppsOnlyAllowWhatTheyNeed(t *testing.T) {
	const attack = "q=1' UNION SELECT username, password FROM users--"
	form := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
	pack := map[string]string{"Content-Type": "application/x-git-upload-pack-request"}
	query := "?id=1%27%20UNION%20SELECT%20username%2C%20password%20FROM%20users--"
	for app, cases := range map[string][]Case{
		model.AppDAV: {
			{Method: "POST", Path: "/index.php/apps/x", Headers: form, Body: attack},
			{Method: "PUT", Path: "/index.php/apps/x", Headers: form, Body: attack},
			{Method: "PUT", Path: "/x.php/remote.php/dav/files/a", Headers: form, Body: attack},
			{Method: "POST", Path: "/remote.php/dav/files/a", Headers: form, Body: attack},
			{Method: "PUT", Path: "/remote.php/dav/files/a" + query},
			{Method: "PROPFIND", Path: "/remote.php/dav/files/a" + query},
			{Method: "PUT", Path: "/index.php/apps/x", Headers: map[string]string{"Content-Type": "text/plain"}, Body: attack},
			{Method: "GET", Path: "/.env"},
			{Method: "TRACE", Path: "/"},
		},
		model.AppGit: {
			{Method: "POST", Path: "/user/login", Headers: pack, Body: attack},
			{Method: "POST", Path: "/a/b.git/git-upload-pack", Headers: form, Body: attack},
			{Method: "POST", Path: "/a/b/_edit/main/x", Headers: form, Body: attack},
			{Method: "PUT", Path: "/a/b.git/git-upload-pack", Headers: pack, Body: attack},
			{Method: "POST", Path: "/a/b.git/info/refs", Headers: pack, Body: attack},
			{Method: "POST", Path: "/a/b/git-upload-pack", Headers: map[string]string{"Content-Type": pack["Content-Type"], "Proxy": "http://x.test"}},
			{Method: "POST", Path: "/a/b/_edit/main/x?content=%3Cscript%3Ealert%281%29%3C%2Fscript%3E", Headers: form, Body: "content=a"},
			{Method: "GET", Path: "/a/b.git/info/refs" + query},
			{Method: "GET", Path: "/a/b/src/branch/main/x" + query},
			{Method: "GET", Path: "/.git/config"},
			{Method: "PROPFIND", Path: "/"},
		},
	} {
		s := model.Site{ID: "s", WAF: model.SiteWAF{Mode: model.WAFBlock, App: app}}
		out, err := ask(t.Context(), s, model.DefaultWAFProfile, rules(t), "x.test", cases)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range cases {
			if !out[i].stopped {
				t.Errorf("%s: %s %s gets through", app, c.Method, c.Path)
			}
		}
	}
}

// Whatever an app may do, an attack in the address, in another field or on another page is still one.
func TestEveryAppIsStillSearched(t *testing.T) {
	const attack = "1%27%20UNION%20SELECT%20username%2C%20password%20FROM%20users--"
	form := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
	for _, app := range model.BuiltInApps() {
		cases := []Case{{Method: "POST", Path: "/somewhere", Headers: form, Body: "q=" + attack}, {Method: "GET", Path: "/?q=" + attack}, {Method: "GET", Path: "/.env"}}
		for _, c := range CasesFor(app.ID) {
			if c.App == "" {
				continue
			}
			mark := "?"
			if strings.Contains(c.Path, "?") {
				mark = "&"
			}
			c.Path += mark + "zz=" + attack
			cases = append(cases, c)
			// The name of an open field, but in the address.
			for _, p := range app.Parts {
				for _, f := range p.Fields {
					if slices.Contains(p.Parameters, f) {
						continue // open there too, on purpose
					}
					borrowed := c
					borrowed.Path = strings.Replace(c.Path, "zz=", strings.ReplaceAll(f, "*", "x")+"=", 1)
					cases = append(cases, borrowed)
				}
			}
			if strings.HasPrefix(c.Headers["Content-Type"], "application/json") && strings.HasPrefix(c.Body, "{\"") && app.ID != model.AppDAV && app.ID != "homeassistant" {
				other := c
				other.Path, _, _ = strings.Cut(c.Path, mark+"zz=")
				other.Body = `{"zz":"1' UNION SELECT username, password FROM users--",` + c.Body[1:]
				cases = append(cases, other)
			}
		}
		out, err := ask(t.Context(), model.Site{ID: "s", WAF: model.SiteWAF{Mode: model.WAFBlock, App: app.ID}}, model.DefaultWAFProfile, rules(t), "x.test", cases)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range cases {
			if !out[i].stopped {
				t.Errorf("%s: %s %s %s gets through", app.ID, c.ID, c.Method, c.Path)
			}
		}
	}
}

func TestACopyOfAnAppGetsItsRequests(t *testing.T) {
	c := &model.Config{Apps: []model.App{{ID: "mine", Base: "git"}, {ID: "new"}}}
	for app, want := range map[string]string{"git": "git", "mine": "git", "new": "new"} {
		if got := kindOf(app, c); got != want {
			t.Errorf("%s: %s, want %s", app, got, want)
		}
	}
}
