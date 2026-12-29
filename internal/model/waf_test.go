package model

import "testing"

// What an attacker sends can become an exclusion with one click, so it must not be able to add
// directives of its own.
func TestExclusionsCannotCarryDirectives(t *testing.T) {
	for _, e := range []Exclusion{
		{RuleID: 942100, Target: `ARGS:a,ctl:ruleEngine=Off`},
		{RuleID: 942100, Target: `ARGS:a"`},
		{RuleID: 942100, Target: "ARGS:a\nSecRuleEngine Off"},
		{RuleID: 942100, Target: `ARGS:/.*/`},
		{RuleID: 942100, Target: `TX:a`},
		{RuleID: 942100, PathKind: "exact", Path: `/a" "id:1,phase:1,allow`},
		{RuleID: 942100, PathKind: "exact", Path: "/a\n"},
		{RuleID: 942100, PathKind: "exact", Path: `/%{tx.a}`},
		{RuleID: 942100, PathKind: "exact", Path: `/a\`},
		{RuleID: 942100, PathKind: "exact"},
		{RuleID: 942100, Path: "/a"},
		{RuleID: 949110},
		{RuleID: 901100},
		{RuleID: 100000},
	} {
		var out Problems
		SiteWAF{Mode: WAFBlock, Exclusions: []Exclusion{e}}.validate(checker{"sites", "s", "s", &out}, KindHTTP, nil, nil, nil)
		if len(out) == 0 {
			t.Errorf("accepted %+v", e)
		}
	}
}
