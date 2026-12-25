package compile

// Addresses that hide a step to the folder above.

import (
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
)

// Envoy resolves "/hook/../admin" before it looks for a rule, but not "/hook/..%2fadmin". An app that decodes
// this itself would answer with /admin, although the rule for /hook let the request in. "..;" is the same
// trick for Java servers, and %25 for apps that decode twice. An encoded slash alone is fine: names of packages
// and projects have them.
const (
	slash    = `(/|\\|%(25)*(2f|5c))`
	climbing = `(?i)[^?]*` + slash + `(\.|%(25)*2e){2}((` + slash + `|;|%(25)*3b|\?).*)?`
)

// noClimbing refuses such addresses. It has to be the first route of a site.
func noClimbing() *routev3.Route {
	return &routev3.Route{Match: &routev3.RouteMatch{PathSpecifier: &routev3.RouteMatch_Prefix{Prefix: "/"},
		Headers: []*routev3.HeaderMatcher{{Name: ":path", HeaderMatchSpecifier: &routev3.HeaderMatcher_StringMatch{StringMatch: &matcherv3.StringMatcher{
			MatchPattern: &matcherv3.StringMatcher_SafeRegex{SafeRegex: &matcherv3.RegexMatcher{Regex: climbing}}}}}}},
		Action: respond(400, "This address is not allowed.\n")}
}
