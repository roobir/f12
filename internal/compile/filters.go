package compile

// Per-route filter configuration: who may connect, host rewriting and cookie persistence.

import (
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	policyv3 "github.com/envoyproxy/go-control-plane/envoy/config/rbac/v3"
	h2mv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/header_to_metadata/v3"
	luav3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/lua/v3"
	rbacv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/rbac/v3"
	sessionv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/stateful_session/v3"
	cookiev3 "github.com/envoyproxy/go-control-plane/envoy/extensions/http/stateful_session/cookie/v3"
	httpv3 "github.com/envoyproxy/go-control-plane/envoy/type/http/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"

	"fmt"

	"github.com/roobir/f12/internal/model"
)

func (c *compiler) siteFilters(s model.Site, scheme string) map[string]*anypb.Any {
	out := map[string]*anypb.Any{}
	if c.Config.Settings.CrowdSec.On() && !s.AnyReputation {
		out[filterListed] = c.listedFilter(s)
	}
	if len(s.AllowFrom) > 0 {
		out[filterRBAC] = c.allowFilter(s.AllowFrom)
	}
	if s.Limit != nil {
		out[filterLimit] = c.limitFilter(s.ID, s.Limit)
	}
	if s.WAF.Mode != model.WAFOff {
		c.wafRoutes(s, out)
	}
	if len(s.ScriptIDs) > 0 {
		out[filterScript] = c.pack(c.siteScripts(s))
	}
	r, ok := c.rewrites[s.RewriteID]
	if !ok {
		return out
	}
	expr, sub := r.Pattern()
	out[filterHost] = c.pack(&h2mv3.Config{RequestRules: []*h2mv3.Config_Rule{{Header: ":authority",
		OnHeaderPresent: &h2mv3.Config_KeyValuePair{MetadataNamespace: "f12.rewrite", Key: "upstream",
			RegexValueRewrite: &matcherv3.RegexMatchAndSubstitute{Pattern: &matcherv3.RegexMatcher{Regex: expr}, Substitution: sub}}}}})
	port := ""
	if p := c.publicPort(); scheme == "https" && p != 443 {
		port = fmt.Sprintf(":%d", p)
	}
	ctx, err := structpb.NewStruct(map[string]any{"origin": r.Origin, "location": r.Location, "cookies": r.Cookies,
		"wildcard": r.Regex || r.Match[0] == '*', "scheme": scheme, "port": port})
	if err != nil && c.err == nil {
		c.err = err
	}
	out[filterRewrite] = c.pack(&luav3.LuaPerRoute{Override: &luav3.LuaPerRoute_Name{Name: "rewrite"}, FilterContext: ctx})
	return out
}

// remote matches visitors from any of these networks.
func remote(networks []string) []*policyv3.Principal {
	out := []*policyv3.Principal{}
	for _, n := range cidrs(networks) {
		out = append(out, &policyv3.Principal{Identifier: &policyv3.Principal_RemoteIp{RemoteIp: n}})
	}
	return out
}

func allowOnly(networks []string) *policyv3.RBAC {
	return &policyv3.RBAC{Action: policyv3.RBAC_ALLOW, Policies: map[string]*policyv3.Policy{"allow_from": {
		Permissions: []*policyv3.Permission{{Rule: &policyv3.Permission_Any{Any: true}}}, Principals: remote(networks)}}}
}

func (c *compiler) allowFilter(networks []string) *anypb.Any {
	return c.pack(&rbacv3.RBACPerRoute{Rbac: &rbacv3.RBAC{Rules: allowOnly(networks)}})
}

func (c *compiler) cookieFilter(p model.Pool, scheme string) *anypb.Any {
	attrs := []*httpv3.CookieAttribute{{Name: "HttpOnly"}}
	if scheme == "https" {
		attrs = append(attrs, &httpv3.CookieAttribute{Name: "Secure"})
	}
	same := p.Persistence.SameSite
	if same == "" || (same == "None" && scheme != "https") {
		same = "Lax"
	}
	attrs = append(attrs, &httpv3.CookieAttribute{Name: "SameSite", Value: same})
	// Envoy takes HttpOnly and Secure as attributes, which are set above.
	// nosemgrep: cookie-missing-httponly, cookie-missing-secure
	state := &cookiev3.CookieBasedSessionState{Cookie: &httpv3.Cookie{Name: p.Persistence.CookieName, Path: "/",
		Ttl: secs(p.Persistence.TTLSecs), Attributes: attrs}}
	return c.pack(&sessionv3.StatefulSessionPerRoute{Override: &sessionv3.StatefulSessionPerRoute_StatefulSession{
		StatefulSession: &sessionv3.StatefulSession{SessionState: &corev3.TypedExtensionConfig{Name: "envoy.http.stateful_session.cookie", TypedConfig: c.pack(state)}}}})
}
