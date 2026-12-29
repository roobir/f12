package waf

// Other ways to write the address of an endpoint, which many apps read as the same: /static//admin, /static/admin;v=1 or
// /static/Admin. Without this, such a request would count for /static/*, which may take more than /static/admin does.

import (
	"strings"

	"github.com/roobir/f12/internal/model"
)

// otherSpellings returns, by number, what matches an endpoint in any spelling. Endpoints that no less specific one could stand in
// for have none.
func otherSpellings(list []model.Endpoint) map[int]place {
	out, open, anyCase := map[int]place{}, false, !caseMatters(list)
	for _, i := range bySpecificity(list) {
		if x := spelling(list[i], anyCase); open && x.path != "" {
			out[i] = x
		}
		open = open || strings.ContainsAny(list[i].Path, "*{")
	}
	return out
}

func spelling(e model.Endpoint, anyCase bool) place {
	path, below := strings.CutSuffix(e.Path, "*")
	path = strings.Trim(path, "/")
	if path == "" {
		return place{}
	}
	const (
		extra = `(?:;[^/]*)?`     // what Java keeps out of a path
		slash = `(?:/+;[^/]*)*/+` // and it can stand alone, as in /static/;v=1/admin
		end   = `(?:/+(?:;[^/]*)?)*$`
	)
	segments := []string{}
	for s := range strings.SplitSeq(path, "/") {
		segments = append(segments, slash+pattern(s, e))
	}
	out := "^" + strings.Join(segments, extra) + extra
	if below {
		out += "/.*$"
	} else {
		out += end
	}
	if anyCase {
		return place{"(?i)" + out, patterns(e, true)}
	}
	return place{out, patterns(e, false)}
}

// caseMatters reports whether two endpoints differ only in upper and lower case somewhere.
func caseMatters(list []model.Endpoint) bool {
	seen := map[string]string{}
	for _, e := range list {
		for s := range strings.SplitSeq(e.Path, "/") {
			if strings.Contains(s, "{") {
				continue
			}
			small := strings.ToLower(s)
			if before, ok := seen[small]; ok && before != s {
				return true
			}
			seen[small] = s
		}
	}
	return false
}
