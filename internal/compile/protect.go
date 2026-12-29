package compile

// Rules that keep people out: they deny, only admit some networks, or limit how often somebody may ask.

import (
	"regexp"
	"strings"

	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"

	"github.com/roobir/f12/internal/model"
)

// Many apps read "//admin", "/admin%2Fusers", "/;/admin" and "/admin;x/users" as if they were written plainly, and Express
// and IIS take "/Admin" for it too. Envoy does not, and so would let these past the rule for /admin. More routes after such
// a rule catch them.
//
// Envoy refuses an expression of more than 100 steps, and one that already runs cannot be told otherwise. So there are
// several small ones, which all have to match: one for each pair of folders that follow each other.
const (
	anyCase = `(?i)`
	odd     = anyCase + `[^?]*(?:;|\\|//|%(?:25)*(?:2[ef]|3b|5c)).*`
	aSlash  = `(?:[/\\]|%(?:25)*(?:2f|5c))`
	// One or more slashes. Between them can be a dot, which means the same folder, and what follows a ;, which Java drops.
	slashes = `(?:\.?(?:(?:;|%3b)[^/?]*)?` + aSlash + `)+`
	// What may follow the last folder.
	below     = `(?:[/\\;]|%(?:25)*(?:2f|3b|5c)).*`
	orNothing = `(?:(?:[/\\;?]|%(?:25)*(?:2f|3b|5c)).*)?`
	exactly   = aSlash + `*(?:(?:[;?]|%3b).*)?`
	// longest is how much of the name of a folder is compared, for the same limit.
	longest = 16
)

// protects leaves out rules that open a path without signing in. What those do not match needs signing in.
func protects(r model.Rule) bool {
	return !r.Open && r.PathKind != "regex" && (r.Action == "deny" || len(r.AllowFrom) > 0 || r.Limit != nil)
}

// otherSpellings match what apps may read as the path of a rule, although it is written in another way. There are none for
// a rule about the whole site.
func otherSpellings(r model.Rule) []*routev3.RouteMatch {
	folders := strings.FieldsFunc(r.Path, func(c rune) bool { return c == '/' })
	if len(folders) == 0 || strings.ContainsAny(r.Path, "?#") {
		return nil
	}
	end := orNothing
	switch {
	case strings.HasSuffix(r.Path, "/"):
		end = below
	case r.PathKind == "exact":
		end = exactly
	}
	capitals, m := match(r), match(r)
	capitals.CaseSensitive = boolean(false)
	m.PathSpecifier = &routev3.RouteMatch_Prefix{Prefix: "/"}
	m.Headers = append(m.Headers, pathLike(odd))
	if len(folders) == 1 {
		m.Headers = append(m.Headers, pathLike(anyCase+slashes+folder(folders[0], end)))
		return []*routev3.RouteMatch{capitals, m}
	}
	for i := range folders[1:] {
		start, after := slashes, below
		if i > 0 {
			start = "[^?]*" + aSlash
		}
		if i == len(folders)-2 {
			after = end
		}
		m.Headers = append(m.Headers, pathLike(anyCase+start+folder(folders[i], "")+slashes+folder(folders[i+1], after)))
	}
	return []*routev3.RouteMatch{capitals, m}
}

func folder(name, end string) string {
	if len(name) > longest {
		return regexp.QuoteMeta(strings.ToValidUTF8(name[:longest], "")) + ".*"
	}
	return regexp.QuoteMeta(name) + end
}

func pathLike(expr string) *routev3.HeaderMatcher {
	return &routev3.HeaderMatcher{Name: ":path", HeaderMatchSpecifier: &routev3.HeaderMatcher_StringMatch{StringMatch: &matcherv3.StringMatcher{
		MatchPattern: &matcherv3.StringMatcher_SafeRegex{SafeRegex: &matcherv3.RegexMatcher{Regex: expr}}}}}
}
