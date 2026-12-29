package waf

// What the filter has to know about some kinds of apps. The Core Rule Set takes their normal requests for
// attacks: WebDAV has methods of its own, and synchronised files and code can contain anything and have any name.
// Every rule here names the requests it is for, so everything else is checked as on other sites.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
)

// restricted are the headers that the Core Rule Set refuses.
var restricted = []string{"content-encoding", "proxy", "lock-token", "content-range", "if", "x-http-method-override", "x-http-method", "x-method-override",
	"x-middleware-subrequest", "expect"}

const (
	// These rules look for names of files that nobody should ask for. Here such files belong to the person who asks.
	anyFileName = "ctl:ruleRemoveById=920440,ctl:ruleRemoveTargetById=930120;REQUEST_FILENAME,ctl:ruleRemoveTargetById=930130;REQUEST_FILENAME," +
		"ctl:ruleRemoveTargetById=932130;REQUEST_FILENAME,ctl:ruleRemoveTargetById=932160;REQUEST_FILENAME,ctl:ruleRemoveTargetById=933150;REQUEST_FILENAME," +
		"ctl:ruleRemoveTargetById=933210;REQUEST_FILENAME,ctl:ruleRemoveTargetById=942120;REQUEST_FILENAME"
	// A stored file is not a request to the app. The type is that of the file, so it says nothing either.
	anyBody = "ctl:requestBodyAccess=Off,ctl:ruleRemoveById=920420"

	firstAppRule = 190001
)

// between puts entries between bars, see contentTypes.
func between(list []string) string {
	var out strings.Builder
	for _, x := range list {
		out.WriteString(" |" + x + "|")
	}
	return out.String()
}

// appSetup returns the variables for the Core Rule Set, and the rules, for the app of a site. The rules must stand
// before those of the Core Rule Set. IDs from 100,000 to 199,999 are for local use, and those from 100,001 on belong
// to the exceptions of a site.
func appSetup(a *model.App, c *patch.Catalogue) (allowedMethods, allowedTypes, variables string, rules []string) {
	if a == nil {
		return methods, contentTypes, "", nil
	}
	if len(a.Headers) > 0 {
		variables = "," + headersWithout(a.Headers...)
	}
	id := firstAppRule
	add := func(conditions []string, actions string) {
		rules = append(rules, chain(id, conditions, actions)...)
		id++
	}
	for _, p := range a.Parts {
		where, actions := conditionsOf(p), []string{}
		if p.FileNames {
			actions = append(actions, anyFileName)
			for _, x := range c.Patches {
				if x.Group == patch.GroupScan {
					actions = append(actions, exceptionFor(x.First()))
				}
			}
		}
		if p.Body {
			actions = append(actions, anyBody)
		}
		if len(p.Headers) > 0 {
			actions = append(actions, headersWithout(slices.Concat(a.Headers, p.Headers)...))
		}
		for _, r := range p.Rules {
			actions = append(actions, exceptionFor(r))
		}
		for _, name := range p.Parameters {
			actions = append(actions, ignore(name, "ARGS", "ARGS_GET"))
		}
		if len(actions) > 0 {
			add(where, strings.Join(actions, ","))
		}
		for _, name := range p.Fields {
			// Rules see one list with the parameters of the address and the fields of the body. Without the
			// condition, an attack in the address could borrow the name of the field.
			add(append(slices.Clone(where), fmt.Sprintf(`SecRule &ARGS_GET:%s "@eq 0"`, selector(name))), ignore(name, "ARGS", "ARGS_POST"))
		}
	}
	return methods + between(a.Methods), contentTypes + between(a.Types), variables, rules
}

func conditionsOf(p model.AppPart) []string {
	operator := map[string]string{"exact": "@streq", "prefix": "@beginsWith", "regex": "@rx"}[p.PathKind]
	out := []string{fmt.Sprintf(`SecRule REQUEST_FILENAME "%s %s"`, operator, p.Path),
		`SecRule REQUEST_FILENAME "!@rx (?:^|[/\x5c])\.\.(?:[/\x5c;]|$)"`} // the app could read another path than F12
	if len(p.Methods) > 0 {
		out = append(out, fmt.Sprintf(`SecRule REQUEST_METHOD "@rx ^(?:%s)$"`, strings.Join(p.Methods, "|")))
	}
	if len(p.Types) > 0 {
		types := make([]string, len(p.Types))
		for i, t := range p.Types {
			types[i] = regexp.QuoteMeta(t)
		}
		out = append(out, fmt.Sprintf(`SecRule REQUEST_HEADERS:Content-Type "@rx ^(?i:%s)\s*(?:;|$)"`, strings.Join(types, "|")))
	}
	return out
}

// chain makes one rule of conditions that must all hold. The actions belong to the last one.
func chain(id int, conditions []string, actions string) []string {
	out := make([]string, len(conditions))
	for i, c := range conditions {
		do := "t:none"
		if i == 0 {
			do = fmt.Sprintf("id:%d,phase:1,t:none,noauditlog", id)
		}
		if i == len(conditions)-1 {
			do += "," + actions
		} else {
			do += ",chain"
		}
		out[i] = fmt.Sprintf(`%s "%s"`, c, do)
	}
	return out
}
