package compile

// Sign-in for visitors. Envoy's own filters do all of it, one after the other: the first runs the
// OpenID Connect flow and keeps the session in encrypted cookies, the second checks the ID token
// against the keys of the provider, and the third decides who may enter. The last one only tidies up.

import (
	"net/url"
	"strings"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	jwtv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/jwt_authn/v3"
	luav3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/lua/v3"
	oauthv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/oauth2/v3"
	rbacv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/rbac/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	tlsv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/tls/v3"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/plugins/rewrite"
)

// SignInSecret is what F12 shares with a provider, and the key that protects the sessions.
type SignInSecret struct{ Client, Session []byte }

const (
	ownPaths     = "/.f12/" // never reaches an app
	callbackPath = ownPaths + "callback"
	signOutPath  = ownPaths + "sign-out"

	idTokenHeader = "x-f12-id-token" //nolint:gosec // a name, and only used between two filters
	claims        = "claims"         // the metadata with the content of the ID token
	jwtFilter     = "envoy.filters.http.jwt_authn"

	// identityHeaders tell the app who it is, with the names that oauth2-proxy made common.
	identityHeaders = "x-auth-request-"
)

func clientSecretName(provider string) string  { return "signin-client-" + provider }
func sessionSecretName(provider string) string { return "signin-session-" + provider }

func (c *compiler) signInSecrets() (out []proto.Message) {
	for _, p := range c.Config.Identity {
		if s, ok := c.SignIn[p.ID]; ok {
			out = append(out, generic(clientSecretName(p.ID), clientSecret(p, s.Client)), generic(sessionSecretName(p.ID), s.Session))
		}
	}
	return out
}

// clientSecret is what Envoy has to be given. In a form, it leaves percent signs and spaces as they
// are, so the provider would read another secret.
func clientSecret(p model.IdentityProvider, secret []byte) []byte {
	if p.BasicAuth {
		return secret
	}
	return []byte(strings.ReplaceAll(url.QueryEscape(string(secret)), "+", "%20"))
}

func generic(name string, value []byte) *tlsv3.Secret {
	return &tlsv3.Secret{Name: name, Type: &tlsv3.Secret_GenericSecret{GenericSecret: &tlsv3.GenericSecret{Secret: inlineBytes(value)}}}
}

// signInFilters are idle until a site uses them.
func (c *compiler) signInFilters() []*hcmv3.HttpFilter {
	check := &jwtv3.JwtAuthentication{Providers: map[string]*jwtv3.JwtProvider{}, RequirementMap: map[string]*jwtv3.JwtRequirement{}}
	for _, p := range c.Config.Identity {
		if _, ready := c.SignIn[p.ID]; ready && c.Config.SignsInWith(p.ID) {
			check.Providers[p.ID] = tokenCheck(p)
			check.RequirementMap[p.ID] = &jwtv3.JwtRequirement{RequiresType: &jwtv3.JwtRequirement_ProviderName{ProviderName: p.ID}}
		}
	}
	return []*hcmv3.HttpFilter{c.httpFilter(filterSignIn, &oauthv3.OAuth2{}), c.httpFilter(filterClaims, check),
		c.httpFilter(filterMembers, &rbacv3.RBAC{}), c.httpFilter(filterCookies, &luav3.Lua{DefaultSourceCode: inline("-- inactive"),
			ClearRouteCache: boolean(false), SourceCodes: map[string]*corev3.DataSource{"cookies": inline(rewrite.Cookies)}})}
}

func tokenCheck(p model.IdentityProvider) *jwtv3.JwtProvider {
	return &jwtv3.JwtProvider{
		Issuer: p.Issuer, Audiences: []string{p.ClientID}, FromHeaders: []*jwtv3.JwtHeader{{Name: idTokenHeader}}, PayloadInMetadata: claims,
		// The session ends with its cookie, which nobody can change. Some providers let the ID token
		// end earlier, and then visitors would be refused in between instead of signing in again.
		ClockSkewSeconds: 366 * 24 * 3600,
		// Envoy gets the keys ahead of time. This is how long it can do without the provider, but also
		// how long it can take until it knows a new key.
		JwksSourceSpecifier: &jwtv3.JwtProvider_RemoteJwks{RemoteJwks: &jwtv3.RemoteJwks{CacheDuration: secs(600), RetryPolicy: providerRetries(),
			HttpUri:    &corev3.HttpUri{Uri: p.KeysURL, Timeout: secs(5), HttpUpstreamType: &corev3.HttpUri_Cluster{Cluster: clusterName(model.KeysPool(p.ID))}},
			AsyncFetch: &jwtv3.JwksAsyncFetch{FastListener: true, FailedRefetchDuration: secs(5)}}},
	}
}

// signInRoutes makes a site ask for a session. It reports false if it cannot, and then the site
// must stay closed.
func (c *compiler) signInRoutes(s model.Site, out map[string]*anypb.Any) bool {
	p, known := c.providers[s.SignIn.ProviderID]
	if _, ready := c.SignIn[p.ID]; !known || !ready {
		return false
	}
	out[filterSignIn] = c.pack(&oauthv3.OAuth2PerRoute{Config: c.oauth(s, p)})
	out[filterClaims] = c.pack(&jwtv3.PerRouteConfig{RequirementSpecifier: &jwtv3.PerRouteConfig_RequirementName{RequirementName: p.ID}})
	out[filterMembers] = c.pack(&rbacv3.RBACPerRoute{Rbac: &rbacv3.RBAC{Rules: members(p, s.SignIn.Groups)}})
	out[filterCookies] = c.pack(&luav3.LuaPerRoute{Override: &luav3.LuaPerRoute_Name{Name: "cookies"}})
	return true
}

// signInOff opens one route of a site that needs sign-in elsewhere. The cookies are still removed.
func (c *compiler) signInOff(out map[string]*anypb.Any) {
	for _, name := range []string{filterSignIn, filterClaims, filterMembers} {
		out[name] = c.pack(&routev3.FilterConfig{Disabled: true, Config: c.pack(&emptypb.Empty{})})
	}
}
