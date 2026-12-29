package waf

// The same decisions as in the rules, for the rest of F12.

import (
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// Choose returns the number of the endpoint that takes a request, or -1.
func Choose(l *model.EndpointList, path, method string) int {
	out, spellings := -1, otherSpellings(l.Endpoints)
	for _, same := range addresses(l.Endpoints) {
		here, known := -1, false
		for _, i := range same {
			if x, has := spellings[i]; has && x.match(path) {
				out = -1
			}
			if !address(l.Endpoints[i]).match(path) {
				continue
			}
			if known = true; slices.Contains(withHead(l.Endpoints[i].Methods), method) {
				here = i
			}
		}
		if known {
			out = here
		}
	}
	return out
}

// Example returns a path that an endpoint takes.
func Example(e model.Endpoint) string {
	values := map[string]string{}
	for _, p := range e.Parameters {
		if p.In == model.InPath {
			values[p.Name] = map[string]string{model.TypeWhole: "1", model.TypeUUID: "123e4567-e89b-12d3-a456-426614174000"}[p.Type]
		}
	}
	path := variable.ReplaceAllStringFunc(e.Path, func(name string) string {
		if v := values[name[1:len(name)-1]]; v != "" {
			return v
		}
		return "x"
	})
	if below, is := strings.CutSuffix(path, "*"); is {
		return below + "x" // /blog/ alone could also be the endpoint /blog
	}
	return path
}

// TakesType reports whether one of the types, which can have a *, is this one.
func TakesType(types []string, t string) bool {
	return slices.ContainsFunc(types, func(x string) bool {
		re, err := regexp.Compile(typeExpression([]string{x}))
		return err == nil && re.MatchString(t)
	})
}

func typeExpression(list []string) string {
	types := make([]string, len(list))
	for i, t := range list {
		types[i] = strings.ReplaceAll(regexp.QuoteMeta(t), `\*`, `[^/;\s]+`)
	}
	return `^(?i:` + strings.Join(types, "|") + `)\s*(?:;|$)`
}
