package patch

import (
	"slices"
	"strings"
	"testing"
)

func TestNamesInsideJSON(t *testing.T) {
	for on, want := range map[string]string{"json.code": "code", "json.a.b": "b", "json.tags.0": "tags", "json.tags[0]": "tags", "json.a.0.b.12": "b", "json.0": "0", "json.a.b2": "b2"} {
		if got, json := fields(Rule{{On: []string{"ARGS_POST:" + on}}}); got != want || !json {
			t.Errorf("%s: %q %v", on, got, json)
		}
	}
	for _, c := range []Condition{{On: []string{"ARGS_POST:/^json\\.a/"}}, {On: []string{"ARGS_POST_NAMES"}, Operator: "rx", Value: `^json\.(?:a|b)`}} {
		if got, json := fields(Rule{c, {On: []string{"ARGS_POST:json.code"}}}); got != "" || !json {
			t.Errorf("%v: %q %v", c, got, json)
		}
	}
	if got, json := fields(Rule{{On: []string{"ARGS_POST:json"}}, {On: []string{"ARGS_POST:id"}}}); got != "" || json {
		t.Errorf("a form: %q %v", got, json)
	}
}

func TestWhereDisguisedBodiesAreRefused(t *testing.T) {
	body := Condition{On: []string{"ARGS_POST:json.code"}, Operator: "contains", Value: "x"}
	for _, c := range []struct {
		operator, value string
		rules           int
	}{{"contains", "/validate/code", 2}, {"streq", "/run", 2}, {"endsWith", "/aht/", 2}, {"contains", "/api/", 1}, {"contains", "/api/v4/", 1}, {"contains", "/api/files/", 1}, {"endsWith", ".php", 1}, {"endsWith", "/", 1}} {
		p := Patch{Number: 1, Rules: []Rule{{{On: []string{"REQUEST_FILENAME"}, Operator: c.operator, Value: c.value}, body}}}
		if got := p.hidden(); len(got) != c.rules {
			t.Errorf("%s %s: %d rules", c.operator, c.value, len(got))
		}
	}
	if got := (Patch{Rules: []Rule{{body}}}).hidden(); len(got) != 0 {
		t.Errorf("without an address: %v", got)
	}
}

// The numbers of a patch have to be enough for all its rules.
func TestEveryPatchHasRoom(t *testing.T) {
	covered := 0
	for _, p := range BuiltIn().Patches {
		hidden := p.hidden()
		if len(p.Rules)+len(hidden) >= perPatch {
			t.Errorf("%s has %d rules and %d about disguised bodies", p.ID, len(p.Rules), len(hidden))
		}
		if slices.ContainsFunc(hidden, func(r Rule) bool { return strings.Contains(r[len(r)-1].On[0], "f12_unread") }) {
			covered++
		}
	}
	if covered < 70 {
		t.Errorf("only %d patches refuse bodies that the filter cannot read", covered)
	}
	t.Logf("%d patches", covered)
}
