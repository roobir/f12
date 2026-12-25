package waf

import (
	"testing"

	"github.com/roobir/f12/internal/model"
)

// An exclusion must work for its parameter on its page, and nowhere else.
func TestExclusionsStayNarrow(t *testing.T) {
	exclude := []model.Exclusion{}
	for _, id := range []int{941100, 941110, 941160, 941390} {
		exclude = append(exclude, model.Exclusion{RuleID: id, Target: "ARGS_GET:q", PathKind: "prefix", Path: "/search"})
	}
	s := site(model.WAFBlock, append(exclude, model.Exclusion{RuleID: 942100, PathKind: "exact", Path: "/sql"})...)
	for uri, want := range map[string]int{
		"/search?q=" + xss:                 0,
		"/search/all?q=" + xss:             0,
		"/search?other=" + xss:             403,
		"/search?q=" + sqli:                403,
		"/other?q=" + xss:                  403,
		"/?next=/search&q=" + xss:          403,
		"/sql?id=" + sqli:                  0,
		"/sql/more?id=" + sqli:             403,
		"/search?q=" + xss + "&id=" + sqli: 403,
	} {
		if status, ids := ask(t, s, model.DefaultWAFProfile, "GET", uri, "", ""); status != want {
			t.Errorf("%s: %d instead of %d, rules %v", uri, status, want, ids)
		}
	}
	jsonName := site(model.WAFBlock, model.Exclusion{RuleID: 942100, Target: "ARGS_POST:json.filter"})
	if status, ids := ask(t, jsonName, model.DefaultWAFProfile, "POST", "/", js, `{"filter":"1' OR '1'='1"}`); status != 0 {
		t.Errorf("a field in JSON: %d, rules %v", status, ids)
	}
}

func TestEveryExclusionThatValidatesAlsoLoads(t *testing.T) {
	for _, target := range []string{"", "ARGS:a", "ARGS:a.b[0]", "ARGS_NAMES:$x", "REQUEST_COOKIES:sid", "REQUEST_HEADERS:X-Y", "REQUEST_BODY", "XML", "FILES:up"} {
		for _, path := range []string{"", "/", "/a(b)$c+d&e=f:g@h!~*/"} {
			e := model.Exclusion{RuleID: 942100, Target: target, Path: path}
			if path != "" {
				e.PathKind = "prefix"
			}
			s := site(model.WAFBlock, e)
			s.Name, s.Kind, s.Hostnames, s.PoolID = "s", model.KindHTTP, []string{"x.test"}, "p"
			pool := model.Pool{ID: "p", Algorithm: "random", Members: []model.Member{{Address: "192.0.2.1", Port: 80, State: "enabled"}}}
			if err := (&model.Config{Sites: []model.Site{s}, Pools: []model.Pool{pool}}).Validate(); err != nil {
				t.Errorf("%+v: %v", e, err)
			}
			if _, err := Load(s, model.DefaultWAFProfile, rules(t)); err != nil {
				t.Errorf("%+v: %v", e, err)
			}
		}
	}
}
