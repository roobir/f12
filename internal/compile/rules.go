package compile

// One traffic rule, or the site's default, as an Envoy route.

import (
	"regexp"
	"slices"
	"strings"

	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/roobir/f12/internal/model"
)

func exactHeader(name, value string) *routev3.HeaderMatcher {
	return &routev3.HeaderMatcher{Name: name, HeaderMatchSpecifier: &routev3.HeaderMatcher_StringMatch{
		StringMatch: &matcherv3.StringMatcher{MatchPattern: &matcherv3.StringMatcher_Exact{Exact: value}}}}
}

func match(r model.Rule) *routev3.RouteMatch {
	m := &routev3.RouteMatch{}
	switch r.PathKind {
	case "exact":
		m.PathSpecifier = &routev3.RouteMatch_Path{Path: r.Path}
	case "regex":
		m.PathSpecifier = &routev3.RouteMatch_SafeRegex{SafeRegex: &matcherv3.RegexMatcher{Regex: r.Path}}
	default:
		// "/admin" must not match "/administrator", so match whole path segments.
		if p := strings.TrimSuffix(r.Path, "/"); p != "" && p == r.Path && !strings.ContainsAny(p, "?#") {
			m.PathSpecifier = &routev3.RouteMatch_PathSeparatedPrefix{PathSeparatedPrefix: p}
		} else {
			m.PathSpecifier = &routev3.RouteMatch_Prefix{Prefix: r.Path}
		}
	}
	if r.Method != "" {
		m.Headers = append(m.Headers, exactHeader(":method", strings.ToUpper(r.Method)))
	}
	switch name := strings.ToLower(r.HeaderName); {
	case name == "":
	case r.HeaderValue == "": // any value will do
		m.Headers = append(m.Headers, &routev3.HeaderMatcher{Name: name, HeaderMatchSpecifier: &routev3.HeaderMatcher_PresentMatch{PresentMatch: true}})
	default:
		m.Headers = append(m.Headers, exactHeader(name, r.HeaderValue))
	}
	return m
}

// ruleRoutes is a rule, and after it what keeps other spellings of its path from getting past it.
func (c *compiler) ruleRoutes(s model.Site, r model.Rule, scheme string) []*routev3.Route {
	out := c.ruleAction(s, r, scheme)
	r.Open = r.Open && s.SignIn != nil
	if r.Open {
		if out.TypedPerFilterConfig == nil {
			out.TypedPerFilterConfig = map[string]*anypb.Any{}
		}
		c.signInOff(out.TypedPerFilterConfig)
	}
	routes := []*routev3.Route{out}
	if !protects(r) {
		return routes
	}
	for _, other := range otherSpellings(r) {
		again := c.ruleAction(s, r, scheme)
		if again.Match = other; r.PathRewrite != "" { // the rewrite only knows the plain path
			again = &routev3.Route{Match: other, Action: respond(400, "This address is not allowed.\n")}
		}
		routes = append(routes, again)
	}
	return routes
}

func (c *compiler) ruleAction(s model.Site, r model.Rule, scheme string) *routev3.Route {
	switch r.Action {
	case "deny":
		return &routev3.Route{Match: match(r), Action: respond(403, "Not allowed.\n")}
	case "redirect":
		out := &routev3.Route{Match: match(r), Action: &routev3.Route_Redirect{Redirect: redirect(r.RedirectTo)}}
		if len(r.AllowFrom) > 0 {
			out.TypedPerFilterConfig = map[string]*anypb.Any{filterRBAC: c.allowFilter(r.AllowFrom)}
		}
		return out
	}
	return c.forward(s, r, match(r), scheme)
}

func (c *compiler) forward(s model.Site, r model.Rule, m *routev3.RouteMatch, scheme string) *routev3.Route {
	idle := s.IdleSecs
	if idle == 0 {
		idle = 300
	}
	// No overall deadline: long uploads and WebSockets are normal. Silence ends a request.
	a := &routev3.RouteAction{Timeout: secs(0), IdleTimeout: secs(idle), HashPolicy: hashPolicy(c.pools[r.PoolID]),
		ClusterSpecifier: &routev3.RouteAction_Cluster{Cluster: clusterName(r.PoolID)},
		// Only failures where the backend cannot have acted on the request are retried.
		RetryPolicy: &routev3.RetryPolicy{RetryOn: "connect-failure,refused-stream,reset-before-request", NumRetries: wrapperspb.UInt32(2)}}
	if r.CanaryPoolID != "" && r.CanaryPercent > 0 {
		a.ClusterSpecifier = &routev3.RouteAction_WeightedClusters{WeightedClusters: &routev3.WeightedCluster{
			Clusters: []*routev3.WeightedCluster_ClusterWeight{
				{Name: clusterName(r.PoolID), Weight: u32(100 - r.CanaryPercent)},
				{Name: clusterName(r.CanaryPoolID), Weight: u32(r.CanaryPercent)}}}}
	}
	rewritePath(a, r)
	out := &routev3.Route{Match: m, Action: &routev3.Route_Route{Route: a}, StatPrefix: "site",
		RequestHeadersToAdd: append(c.requestHeaders(r, scheme), c.identity(s)...), RequestHeadersToRemove: slices.Concat(r.RemoveHeaders, untrusted(s), []string{listedHeader})}
	out.TypedPerFilterConfig = map[string]*anypb.Any{}
	if len(r.AllowFrom) > 0 {
		out.TypedPerFilterConfig[filterRBAC] = c.allowFilter(r.AllowFrom)
	}
	if r.Limit != nil {
		out.TypedPerFilterConfig[filterLimit] = c.limitFilter(s.ID, r.Limit)
	}
	if p := c.pools[r.PoolID]; p.Persistence.Kind == "cookie" {
		out.TypedPerFilterConfig[filterSession] = c.cookieFilter(p, scheme)
		if c.sealed(r) {
			out.TypedPerFilterConfig[filterSeal] = c.sealFilter(p)
		}
	}
	return out
}

func rewritePath(a *routev3.RouteAction, r model.Rule) {
	switch {
	case r.PathRewrite == "":
	case r.PathKind == "regex":
		_, sub := model.RewriteProfile{Regex: true, To: r.PathRewrite}.Pattern()
		a.RegexRewrite = &matcherv3.RegexMatchAndSubstitute{Pattern: &matcherv3.RegexMatcher{Regex: r.Path}, Substitution: sub}
	case strings.TrimSuffix(r.Path, "/") == r.Path && r.PathKind == "prefix":
		// "/app" -> "/" must turn "/app/x" into "/x", not "//x".
		a.RegexRewrite = &matcherv3.RegexMatchAndSubstitute{Pattern: &matcherv3.RegexMatcher{Regex: "^" + regexp.QuoteMeta(r.Path) + "/?"},
			Substitution: strings.ReplaceAll(strings.TrimSuffix(r.PathRewrite, "/"), `\`, `\\`) + "/"}
	default:
		a.PrefixRewrite = r.PathRewrite
	}
}

func hashPolicy(p model.Pool) []*routev3.RouteAction_HashPolicy {
	switch p.Persistence.Kind {
	case "source":
		return []*routev3.RouteAction_HashPolicy{{PolicySpecifier: &routev3.RouteAction_HashPolicy_ConnectionProperties_{
			ConnectionProperties: &routev3.RouteAction_HashPolicy_ConnectionProperties{SourceIp: true}}}}
	case "header":
		return []*routev3.RouteAction_HashPolicy{{PolicySpecifier: &routev3.RouteAction_HashPolicy_Header_{
			Header: &routev3.RouteAction_HashPolicy_Header{HeaderName: p.Persistence.Header}}}}
	}
	return nil
}
