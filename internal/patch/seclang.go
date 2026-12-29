package patch

// From data to directives.

import (
	"fmt"
	"slices"
	"strings"
)

// blockHere lets a rule end its own request also on a site that is learning, where the engine only detects.
const blockHere = "ctl:ruleEngine=On"

// watched marks a rule that would block. The filter reports a request when a rule with "deny" in it matched, see
// package attack, and this tag is how a rule that only watches gets such a word without its effect.
const watched = "tag:'deny'"

// Directives returns the rules of a patch. They stand on their own: they add no points and need no other rules.
func (p Patch) Directives(block bool) string {
	out := []string{}
	for i, r := range p.Rules {
		out = append(out, p.rule(p.First()+i, r, block))
	}
	return strings.Join(out, "\n")
}

// NeedsRawBody reports whether a patch looks at the body as it was sent, which the engine only keeps when asked.
func (p Patch) NeedsRawBody() bool {
	return slices.ContainsFunc(p.Rules, func(r Rule) bool {
		return slices.ContainsFunc(r, func(c Condition) bool { return slices.Contains(c.On, "REQUEST_BODY") })
	})
}

func (p Patch) rule(id int, r Rule, block bool) string {
	phase, action := 1, "pass,"+watched // the first phase answers before the body arrives
	if slices.ContainsFunc(r, Condition.needsBody) {
		phase = 2
	}
	if block {
		action = "deny,status:403"
	}
	lines := make([]string, len(r))
	for i, c := range r {
		actions := []string{}
		if i == 0 {
			actions = append(actions, fmt.Sprintf("id:%d,phase:%d,%s,severity:2,msg:'%s: %s (%s)'", id, phase, action, p.Product, p.Effect, p.ID),
				"logdata:'Matched Data: %{MATCHED_VAR} found within %{MATCHED_VAR_NAME}: %{MATCHED_VAR}'")
		}
		actions = append(actions, "t:none")
		for _, t := range c.Transform {
			actions = append(actions, "t:"+t)
		}
		if i < len(r)-1 {
			actions = append(actions, "chain")
		} else if block { // the last condition, so everything before it matched
			actions = append(actions, blockHere)
		}
		lines[i] = strings.Repeat("  ", min(i, 1)) + "SecRule " + c.variables() + ` "@` + c.Operator + argument(c.Value) + `" "` + strings.Join(actions, ",") + `"`
	}
	return strings.Join(lines, "\n")
}

func (c Condition) needsBody() bool {
	return slices.ContainsFunc(c.On, func(on string) bool {
		name, _, _ := strings.Cut(on, ":")
		return variables[name]
	})
}

func (c Condition) variables() string {
	if !c.Count {
		return strings.Join(c.On, "|")
	}
	return "&" + strings.Join(c.On, "|&")
}

func argument(value string) string {
	if value == "" {
		return ""
	}
	return " " + strings.ReplaceAll(value, `"`, `\"`)
}
