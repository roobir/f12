package compile

// Who may enter a site after signing in, and what the app gets to know about them.

import (
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	policyv3 "github.com/envoyproxy/go-control-plane/envoy/config/rbac/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"

	"github.com/roobir/f12/internal/model"
)

// members admits these groups, or everybody with a token of this provider.
func members(p model.IdentityProvider, groups []string) *policyv3.RBAC {
	who := []*policyv3.Principal{hasClaim("iss", p.Issuer)}
	if len(groups) > 0 {
		who = append(who, hasClaim(p.Groups, groups...))
	}
	return &policyv3.RBAC{Action: policyv3.RBAC_ALLOW, Policies: map[string]*policyv3.Policy{"members": {
		Permissions: []*policyv3.Permission{{Rule: &policyv3.Permission_Any{Any: true}}},
		Principals:  []*policyv3.Principal{{Identifier: &policyv3.Principal_AndIds{AndIds: &policyv3.Principal_Set{Ids: who}}}}}}}
}

// hasClaim matches when a claim is one of the values, or a list with one of them.
func hasClaim(name string, values ...string) *policyv3.Principal {
	any := []*policyv3.Principal{}
	for _, v := range values {
		is := &matcherv3.ValueMatcher{MatchPattern: &matcherv3.ValueMatcher_StringMatch{StringMatch: &matcherv3.StringMatcher{
			MatchPattern: &matcherv3.StringMatcher_Exact{Exact: v}}}}
		has := &matcherv3.ValueMatcher{MatchPattern: &matcherv3.ValueMatcher_ListMatch{ListMatch: &matcherv3.ListMatcher{
			MatchPattern: &matcherv3.ListMatcher_OneOf{OneOf: is}}}}
		for _, m := range []*matcherv3.ValueMatcher{is, has} {
			any = append(any, &policyv3.Principal{Identifier: &policyv3.Principal_SourcedMetadata{SourcedMetadata: &policyv3.SourcedMetadata{
				MetadataMatcher: &matcherv3.MetadataMatcher{Filter: jwtFilter, Value: m, Path: []*matcherv3.MetadataMatcher_PathSegment{key(claims), key(name)}}}}})
		}
	}
	return &policyv3.Principal{Identifier: &policyv3.Principal_OrIds{OrIds: &policyv3.Principal_Set{Ids: any}}}
}

func key(name string) *matcherv3.MetadataMatcher_PathSegment {
	return &matcherv3.MetadataMatcher_PathSegment{Segment: &matcherv3.MetadataMatcher_PathSegment_Key{Key: name}}
}

// identity tells the app who is there. Whatever visitors send under these names is gone by then.
func (c *compiler) identity(s model.Site) (out []*corev3.HeaderValueOption) {
	if s.SignIn == nil {
		return nil
	}
	for _, h := range [][2]string{{"user", "sub"}, {"preferred-username", "preferred_username"}, {"email", "email"}, {"groups", c.providers[s.SignIn.ProviderID].Groups}} {
		out = append(out, setHeader(identityHeaders+h[0], "%DYNAMIC_METADATA("+jwtFilter+":"+claims+":"+h[1]+")%"))
	}
	return out
}

// borrowed are headers in which apps believe a proxy, and that no visitor has a reason to send. F12 writes the address of the
// visitor to X-Forwarded-For, so another one in Forwarded would be a lie. They go before a script runs, which can set its own.
var borrowed = []string{"forwarded", "remote-user", "remote-groups", "remote-email", "remote-name",
	"x-remote-user", "x-remote-group", "x-remote-groups", "x-remote-email", "x-remote-name",
	"x-webauth-user", "x-webauth-email", "x-webauth-name", "x-webauth-groups",
	"x-forwarded-user", "x-forwarded-groups", "x-forwarded-email", "x-forwarded-preferred-username", "x-forwarded-access-token",
	"x-authentik-username", "x-authentik-groups", "x-authentik-email", "x-authentik-name", "x-authentik-uid", "x-authentik-jwt",
	"x-original-url", "x-rewrite-url"} // some apps read another path in these than the one that the rules looked at

// addresses are more names for X-Forwarded-For. A trusted proxy in front of F12, such as Cloudflare, sets some of them.
var addresses = []string{"true-client-ip", "cf-connecting-ip", "x-client-ip", "x-cluster-client-ip"}

// untrusted lists more of them that some apps use for their own clients, such as an API key with its user. So they only go on a
// site with sign-in, where they must not come from a visitor, least of all on open paths.
func untrusted(s model.Site) []string {
	if s.SignIn == nil {
		return nil
	}
	return []string{"x-auth-user", "x-auth-groups", "x-auth-email", "x-auth-name"}
}
