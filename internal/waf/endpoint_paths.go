package waf

// Addresses of endpoints: which one of them a request is for.

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// bySpecificity orders endpoints so that the last one that fits is the one that says the most: a fixed part counts more than
// a {name}, and that more than *, from left to right.
func bySpecificity(list []model.Endpoint) []int {
	out := make([]int, len(list))
	for i := range out {
		out[i] = i
	}
	slices.SortStableFunc(out, func(a, b int) int {
		x, y := list[a], list[b]
		return cmp.Or(cmp.Compare(rank(x.Path), rank(y.Path)), cmp.Compare(Shape(x.Path), Shape(y.Path)), cmp.Compare(address(x).key(), address(y).key()))
	})
	return out
}

// Shape is a path without the names of its parts. Endpoints of one shape are one address for people, whatever type a part has.
func Shape(path string) string {
	return variable.ReplaceAllString(strings.TrimSuffix(path, "/"), "{}")
}

// PathNames lists the names of the parts of a path, in their order.
func PathNames(path string) (out []string) {
	for _, m := range variable.FindAllStringSubmatch(path, -1) {
		out = append(out, m[1])
	}
	return out
}

// addresses puts endpoints of one shape together, the most specific last.
func addresses(list []model.Endpoint) (out [][]int) {
	for _, i := range bySpecificity(list) {
		if n := len(out); n > 0 && Shape(list[out[n-1][0]].Path) == Shape(list[i].Path) {
			out[n-1] = append(out[n-1], i)
			continue
		}
		out = append(out, []int{i})
	}
	return out
}

func rank(path string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(strings.Trim(path, "/"), "/") {
		switch {
		case part == "*":
			out.WriteByte('0')
		case strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}"):
			out.WriteByte('1')
		case strings.Contains(part, "{"):
			out.WriteByte('2')
		default:
			out.WriteByte('3')
		}
	}
	return out.String()
}

var variable = regexp.MustCompile(`\{([^}]+)\}`)

// address matches the decoded path of an endpoint. A slash at the end makes no difference, as in most apps.
func address(e model.Endpoint) place {
	path, below := strings.CutSuffix(e.Path, "*")
	out := "^" + pattern(strings.TrimSuffix(path, "/"), e)
	if below {
		return place{out + "/.*$", patterns(e, false)}
	}
	return place{out + "/?$", patterns(e, false)}
}

// inPath returns the parameter for a part of the path.
func inPath(e model.Endpoint, name string) (model.Parameter, bool) {
	i := slices.IndexFunc(e.Parameters, func(p model.Parameter) bool { return p.In == model.InPath && p.Name == name })
	if i < 0 {
		return model.Parameter{}, false
	}
	return e.Parameters[i], true
}

func hasPattern(p model.Parameter) bool { return p.Pattern != "" && len(p.Values) == 0 }

// patterns lists what the parts have to match that pattern puts in brackets, in their order.
func patterns(e model.Endpoint, anyCase bool) (out []string) {
	for _, name := range PathNames(e.Path) {
		if p, is := inPath(e, name); is && hasPattern(p) {
			x := expression(p)
			if anyCase { // in addition: without case, [^a-z] matches less than before
				x += "|(?i:" + x + ")"
			}
			out = append(out, "^(?:"+x+")$")
		}
	}
	return out
}

// pattern puts what a {name} may be in its place.
func pattern(path string, e model.Endpoint) string {
	const one = `[^/\x5c;]+`
	var out strings.Builder
	at := 0
	for _, m := range variable.FindAllStringSubmatchIndex(path, -1) {
		out.WriteString(regexp.QuoteMeta(path[at:m[0]]))
		p, is := inPath(e, path[m[2]:m[3]])
		switch x := expression(p); {
		case is && hasPattern(p):
			out.WriteString("(" + one + ")")
		case is && x != "":
			out.WriteString("(?:" + x + ")")
		default:
			out.WriteString(one)
		}
		at = m[1]
	}
	out.WriteString(regexp.QuoteMeta(path[at:]))
	return out.String()
}
