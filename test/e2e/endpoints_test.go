package e2e

// Lists of endpoints: what an app does not answer to never reaches it.

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/learn"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/attack"
)

func shopList() model.EndpointList {
	most := int64(5)
	return model.EndpointList{ID: "l", Name: "Shop", Schemas: map[string]json.RawMessage{"user": json.RawMessage(`{"type":"object","required":["name"],"additionalProperties":false,"properties":{"name":{"type":"string"}}}`)},
		Endpoints: []model.Endpoint{
			{Path: "/", Methods: []string{"GET"}},
			{Path: "/users/{id}", Methods: []string{"GET"}, Parameters: []model.Parameter{{Name: "id", In: model.InPath, Type: model.TypeWhole}, {Name: "q", In: model.InQuery, Type: model.TypeText, Max: &most}}},
			{Path: "/users", Methods: []string{"POST"}, Body: &model.Body{Types: []string{"application/json"}, Required: true, MaxKB: 200, Schema: "user"}},
			{Path: "/files/*", Methods: []string{"PUT"}, Body: &model.Body{Types: []string{"image/png"}, MaxKB: 500}},
			{Path: "/later", Methods: []string{"GET"}, Learning: true},
		}}
}

func (r *rig) expect(want int, method, path, kind, body string) {
	r.t.Helper()
	req, err := http.NewRequestWithContext(r.t.Context(), method, r.url("x.test", path), strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	res, err := r.client().Do(req)
	if err != nil {
		r.t.Errorf("%s %s: %v", method, path, err)
		return
	}
	_, _ = io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if broken := want == http.StatusForbidden && res.StatusCode == http.StatusBadRequest; res.StatusCode != want && !broken { // another rule was first
		r.t.Errorf("%s %s %.60q: %d", method, path, body, res.StatusCode)
	}
}

// unsaid sends content without saying how much it is.
func (r *rig) unsaid(want int, method, path, kind string, size int) {
	r.t.Helper()
	req, err := http.NewRequestWithContext(r.t.Context(), method, r.url("x.test", path), io.MultiReader(strings.NewReader(strings.Repeat("x", size))))
	if err != nil {
		r.t.Fatal(err)
	}
	req.Header.Set("Content-Type", kind)
	res, err := r.client().Do(req)
	if err != nil {
		r.t.Errorf("%s %s: %v", method, path, err)
		return
	}
	res.Body.Close()
	if res.StatusCode != want {
		r.t.Errorf("%s %s with %d bytes: %d", method, path, size, res.StatusCode)
	}
}

func (r *rig) shop() {
	r.t.Helper()
	const js, ok, no = "application/json", http.StatusOK, http.StatusForbidden
	r.expect(ok, "GET", "/", "", "")
	r.expect(ok, "GET", "/users/12?q=abc", "", "")
	r.expect(ok, "POST", "/users", js, `{"name":"Ann"}`)
	r.expect(ok, "PUT", "/files/a.png", "image/png", strings.Repeat("x", 300<<10))
	r.expect(ok, "GET", "/later?a=1", "", "")
	r.expect(no, "GET", "/admin", "", "")
	r.expect(no, "GET", "/users/abc", "", "")
	r.expect(no, "GET", "/users/12?q=abcdef", "", "")
	r.expect(no, "GET", "/users/12?other=1", "", "")
	r.expect(no, "DELETE", "/users/12", "", "")
	r.expect(no, "GET", "/", "text/plain", "abc")
	r.expect(no, "POST", "/users", js, `{"name":"Ann","admin":true}`)
	r.expect(no, "POST", "/users", js, `{"name":"Ann"`)
	r.expect(no, "POST", "/users", "text/plain", `{"name":"Ann"}`)
	r.expect(no, "PUT", "/files/a.png", "image/gif", "abc")
	r.expect(no, "GET", "/users%2f12", "", "")
	r.expect(no, "GET", "//users//12", "", "")
	r.unsaid(no, "PUT", "/files/a.png", "image/png", 600<<10)
	r.unsaid(ok, "PUT", "/files/a.png", "image/png", 60<<10)
}

func TestEndpoints(t *testing.T) {
	r, events := protected(t, hello, model.SiteWAF{Mode: model.WAFLearn})
	s := site("s", "x.test", "p")
	r.put("endpoints", "l", shopList())
	s.WAF = model.SiteWAF{Mode: model.WAFLearn, EndpointsID: "l", Endpoints: model.PatchBlock, RecordFrom: []string{"127.0.0.0/8"}}
	r.put("sites", "s", s)
	r.commit()
	r.shop()
	r.eventually("the filter to report the parameter that is not in the list", func() bool {
		return slices.ContainsFunc(events(), func(e attack.Event) bool { return e.Path == "/later" && !e.Blocked && len(e.Rules) > 0 })
	})
	recorder := learn.Open(t.TempDir() + "/l")
	_, keep := recorder.Sort(events())
	keep()
	list := shopList()
	if s := learn.Suggest(recorder.Pages("s"), &list); !slices.ContainsFunc(s, func(x learn.Suggestion) bool { return x.Replaces == "/later" }) {
		t.Errorf("suggested %+v", s)
	}
	s.WAF.Endpoints = model.PatchWatch
	r.put("sites", "s", s)
	r.commit()
	r.expect(http.StatusOK, "GET", "/admin", "", "")
}

func TestEndpointsOnAnotherHost(t *testing.T) {
	r := startRig(t, true)
	if !r.filters() {
		t.Skip("F12_MODULES and F12_RULES are not set")
	}
	defer r.startAgent()()
	r.hostIs(hosts.Current)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("endpoints", "l", shopList())
	s := site("s", "x.test", "p")
	s.WAF = model.SiteWAF{Mode: model.WAFBlock, EndpointsID: "l", Endpoints: model.PatchBlock}
	r.put("sites", "s", s)
	r.commit()
	r.shop()
}
