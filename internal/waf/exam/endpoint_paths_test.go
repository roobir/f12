package exam

// Addresses whose parts have a pattern or a type of their own, and content of two kinds at one address.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

func TestEndpointParts(t *testing.T) {
	part := func(name, kind, pattern string) []model.Parameter {
		return []model.Parameter{{Name: name, In: model.InPath, Type: kind, Pattern: pattern}}
	}
	const js, urlencoded = "application/json", "application/x-www-form-urlencoded"
	list := model.EndpointList{ID: "l", Name: "l", Endpoints: []model.Endpoint{
		{Path: "/names/{name}", Methods: []string{"GET"}, Parameters: part("name", model.TypeText, "^[a-z]+$")},
		{Path: "/files/{name}", Methods: []string{"GET"}, Parameters: part("name", model.TypeText, ".*[a-z]+.*")},
		{Path: "/pairs/{a}/{b}.txt", Methods: []string{"GET"}, Parameters: append(part("a", model.TypeText, "x|y"), part("b", model.TypeText, "[0-9]+")...)},
		{Path: "/orders/{id}", Methods: []string{"GET"}, Parameters: part("id", model.TypeWhole, "")},
		{Path: "/orders/{code}", Methods: []string{"DELETE"}, Parameters: part("code", model.TypeText, "")},
		{Path: "/media/*", Methods: []string{"GET"}},
		{Path: "/media/{number}", Methods: []string{"POST"}, Parameters: part("number", model.TypeText, "[0-9]+")},
		{Path: "/codes/*", Methods: []string{"GET"}},
		{Path: "/codes/{code}", Methods: []string{"POST"}, Parameters: part("code", model.TypeText, "[^a-z]+")},
		{Path: "/colour", Methods: []string{"GET"}, Parameters: []model.Parameter{{Name: "c", In: model.InQuery, Type: model.TypeText, Pattern: "red | blue"}}},
		{Path: "/both", Methods: []string{"POST"}, Body: &model.Body{Types: []string{js, urlencoded}, Fields: []model.Parameter{{Name: "title", Type: model.TypeText, Required: true}}}},
	}}
	cases := []struct {
		fine bool
		Case
	}{
		{true, get("/names/ann")}, {false, get("/names/ann1")}, {false, get("/names/ann/bob")}, {true, get("/names/ann/")},
		{true, get("/files/a.txt")}, {false, get("/files/x/admin/delete")}, {false, get("/files/12")}, {false, get("/files/a;b")},
		{true, get("/pairs/x/12.txt")}, {false, get("/pairs/z/12.txt")}, {false, get("/pairs/x/ab.txt")}, {false, get("/pairs/xx/12.txt")},
		{true, get("/orders/12")}, {true, method("DELETE", "/orders/12")}, {true, method("DELETE", "/orders/abc")}, {false, get("/orders/abc")}, {false, method("PUT", "/orders/12")},
		{true, get("/media/a/b")}, {true, get("/media/abc")}, {false, get("/media/12")}, {false, get("/media//12")}, {false, get("/media/;v=1/12")}, {false, get("/media/12/;v=1")}, {false, get("/media/12;v=1")}, {true, get("/codes/abc")}, {false, get("/codes//ABC-1")},
		{true, get("/colour?c=red%20")}, {true, get("/colour?c=%20blue")}, {false, get("/colour?c=green")},
		{true, sent("/both", js, `{"title":"a"}`)}, {true, sent("/both", urlencoded, "title=a")}, {false, sent("/both", urlencoded, "")}, {false, sent("/both", urlencoded, "other=a")}, {true, method("POST", "/both")},
	}
	config := &model.Config{Endpoints: []model.EndpointList{list}}
	if p := config.EndpointProblems(); p != nil {
		t.Fatal(p)
	}
	f := rules(t)
	f.Config = config
	s := model.Site{ID: "s", Name: "s", Enabled: true, Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: model.WAFBlock, EndpointsID: "l", Endpoints: model.PatchBlock}}
	all := make([]Case, len(cases))
	for i, c := range cases {
		all[i] = c.Case
	}
	got, err := ask(t.Context(), s, model.DefaultWAFProfile, f, "x.test", all)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got[i].stopped == c.fine {
			t.Errorf("%s %s %s: stopped %v, rules %v", c.Method, c.Path, c.Body, got[i].stopped, got[i].rules)
		}
		path, query, _ := strings.Cut(c.Path, "?")
		if here := waf.Choose(&list, path, c.Method) >= 0; here != c.fine && c.Body == "" && query == "" && len(c.Headers) == 0 {
			t.Errorf("Choose and the rules differ for %s %s", c.Method, c.Path)
		}
	}
}
