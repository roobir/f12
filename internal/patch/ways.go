package patch

// Other ways to send the same field. Many apps read a field from a form and from JSON alike, but the filter gives it another name in
// each, and an attacker chooses which one to send.

import (
	"regexp"
	"slices"
	"strings"
)

// unsaid marks a body that does not say that it is a form, so that the filter may not have taken it apart.
const unsaid = "TX:f12_unsaid"

// everyWay adds the name that a field has in the other kind of body: json.a.b is a.b or a[b] in a form. Many apps also take a field
// of a form from the address.
func (c Condition) everyWay() Condition {
	if c.Count && !c.there() {
		return c // it is about how often a field is there
	}
	on := slices.Clone(c.On)
	for _, o := range c.On {
		name, plain := field(o)
		if !plain {
			continue
		}
		more := []string{}
		add := func(o string) {
			if !slices.Contains(on, o) && onRE.MatchString(o) {
				on = append(on, o)
			}
		}
		if path, json := strings.CutPrefix(name, "json."); json {
			first, rest, deeper := strings.Cut(path, ".")
			more = append(more, path)
			if deeper {
				more = append(more, first+"["+strings.ReplaceAll(rest, ".", "][")+"]")
			}
		} else if add("ARGS_GET:" + name); !strings.Contains(name, "[]") {
			more = append(more, "json."+strings.NewReplacer("][", ".", "[", ".", "]", "").Replace(name))
		}
		for _, m := range more {
			add("ARGS_POST:" + m)
		}
	}
	c.On = on
	return c
}

// there reports whether a condition only asks that a field is there.
func (c Condition) there() bool { return c.Count && c.Operator == "ge" && c.Value == "1" }

// field returns the name of a field of the body, unless that is an expression.
func field(on string) (name string, plain bool) {
	name, found := strings.CutPrefix(on, "ARGS_POST:")
	return name, found && !strings.HasPrefix(name, "/")
}

// unsaidForm returns what to look for in a form that does not say that it is one, or that came as JSON without saying so. The engine
// has no fields then, so this only asks whether all of them are there, with the value of those that have a fixed one.
func unsaidForm(body Rule, exact bool) Rule {
	var all Rule
	either := []string{}
	for _, c := range body {
		names := []string{}
		for _, on := range c.On {
			if name, plain := field(on); plain {
				names = append(names, regexp.QuoteMeta(name))
			}
		}
		switch {
		case c.Count && !c.there() || slices.Contains(c.Transform, "base64Decode") && len(names) == 0:
		case len(c.On) == 1 && (c.On[0] == "ARGS_POST" || c.On[0] == "ARGS_POST_NAMES") && (c.Operator == "contains" || c.Operator == "streq"):
			all = append(all, Condition{On: []string{"REQUEST_BODY"}, Transform: append([]string{"urlDecodeUni"}, c.Transform...), Operator: "contains", Value: c.Value})
		case len(names) == len(c.On):
			all = append(all, inBody(names, c.fixed()))
		default: // the address may have it instead
			either = append(either, names...)
		}
	}
	if len(all) == 0 && len(either) > 0 && exact {
		all = Rule{inBody(either, "")}
	}
	return all
}

// fixed returns an expression for the only value that a condition looks for, if there is one.
func (c Condition) fixed() string {
	if c.Operator != "streq" || slices.ContainsFunc(c.Transform, func(t string) bool { return t != "lowercase" }) {
		return ""
	}
	return regexp.QuoteMeta(c.Value)
}

func inBody(names []string, value string) Condition {
	last := make([]string, len(names)) // in JSON, the name of a[b] is just b
	for i, n := range names {
		last[i] = strings.TrimSuffix(n[strings.LastIndex(n, `\[`)+1:], `\]`)
		last[i] = strings.TrimPrefix(last[i], "[")
	}
	form, json := "", ""
	if value != "" {
		form, json = value+`(?:&|$)`, `\s*['"]?`+value+`['"\s,}]`
	}
	return Condition{On: []string{"REQUEST_BODY"}, Transform: []string{"urlDecodeUni", "jsDecode"}, Operator: "rx",
		Value: `(?i)(?:^|&)\s*(?:` + strings.Join(names, "|") + `)=` + form + `|['"](?:` + strings.Join(last, "|") + `)['"]\s*:` + json}
}
