package compile

// The OpenID Connect flow of a site: where visitors go, how they come back, and their session.

import (
	"fmt"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	oauthv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/oauth2/v3"
	tlsv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/tls/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"

	"github.com/roobir/f12/internal/model"
)

// providerRetries tries another address of the provider if one does not answer at all.
func providerRetries() *corev3.RetryPolicy {
	return &corev3.RetryPolicy{RetryOn: "connect-failure,refused-stream", NumRetries: u32(2)}
}

func (c *compiler) oauth(s model.Site, p model.IdentityProvider) *oauthv3.OAuth2Config {
	host := "https://%REQ(:AUTHORITY)%"
	if port := c.publicPort(); port != 443 {
		host += fmt.Sprintf(":%d", port)
	}
	exact := func(path string) *matcherv3.PathMatcher {
		return &matcherv3.PathMatcher{Rule: &matcherv3.PathMatcher_Path{Path: &matcherv3.StringMatcher{MatchPattern: &matcherv3.StringMatcher_Exact{Exact: path}}}}
	}
	sds := func(name string) *tlsv3.SdsSecretConfig { return &tlsv3.SdsSecretConfig{Name: name, SdsConfig: ads()} }
	lax := &oauthv3.CookieConfig{SameSite: oauthv3.CookieConfig_LAX}
	auth := oauthv3.OAuth2Config_URL_ENCODED_BODY
	if p.BasicAuth {
		auth = oauthv3.OAuth2Config_BASIC_AUTH
	}
	return &oauthv3.OAuth2Config{
		TokenEndpoint: &corev3.HttpUri{Uri: p.TokenURL, Timeout: secs(10),
			HttpUpstreamType: &corev3.HttpUri_Cluster{Cluster: clusterName(model.TokenPool(p.ID))}},
		AuthorizationEndpoint: p.AuthorizationURL, EndSessionEndpoint: p.LogoutURL,
		// Without an address to return to, the provider shows that the visitor is signed out.
		PostLogoutRedirectUri: &oauthv3.PostLogoutRedirectUri{Config: &oauthv3.PostLogoutRedirectUri_Disabled{Disabled: true}},
		Credentials: &oauthv3.OAuth2Credentials{ClientId: p.ClientID, TokenSecret: sds(clientSecretName(p.ID)),
			TokenFormation: &oauthv3.OAuth2Credentials_HmacSecret{HmacSecret: sds(sessionSecretName(p.ID))}, CookieNames: cookieNames()},
		RetryPolicy: providerRetries(),
		RedirectUri: host + callbackPath, OriginalRequestUri: host, AllowedRedirectDomains: s.Hostnames,
		RedirectPathMatcher: exact(callbackPath), SignoutPath: exact(signOutPath),
		AuthScopes: append([]string{"openid"}, p.Scopes...), AuthType: auth,
		ForwardIdToken: &oauthv3.OAuth2TokenForwarding{Header: idTokenHeader},
		// Without refreshing, everybody returns to the provider when the token ends. It then decides
		// again, with the groups of that moment, and usually asks nothing.
		UseRefreshToken: boolean(false), DisableRefreshTokenSetCookie: true, UseAccessTokenExpiryForIdTokenCookie: true, DefaultExpiresIn: secs(3600),
		// Only pages can follow a redirect to the provider. Scripts and images get a 401.
		DenyRedirectMatcher: []*routev3.HeaderMatcher{exactHeader("x-requested-with", "XMLHttpRequest"), {Name: "sec-fetch-mode",
			HeaderMatchSpecifier: &routev3.HeaderMatcher_StringMatch{StringMatch: &matcherv3.StringMatcher{MatchPattern: &matcherv3.StringMatcher_SafeRegex{
				SafeRegex: &matcherv3.RegexMatcher{Regex: "cors|no-cors|same-origin|websocket"}}}}}},
		CookieConfigs: &oauthv3.CookieConfigs{BearerTokenCookieConfig: lax, OauthHmacCookieConfig: lax, OauthExpiresCookieConfig: lax,
			IdTokenCookieConfig: lax, RefreshTokenCookieConfig: lax, OauthNonceCookieConfig: lax, CodeVerifierCookieConfig: lax},
		TokenCookieChunking: &oauthv3.TokenCookieChunking{},
		StatPrefix:          "site." + s.ID,
	}
}

// cookieNames start with __Host-, so browsers accept them only from this very host.
func cookieNames() *oauthv3.OAuth2Credentials_CookieNames {
	const prefix = "__Host-f12-"
	return &oauthv3.OAuth2Credentials_CookieNames{BearerToken: prefix + "access", OauthHmac: prefix + "session", OauthExpires: prefix + "expires",
		IdToken: prefix + "id", RefreshToken: prefix + "refresh", OauthNonce: prefix + "nonce", CodeVerifier: prefix + "verifier"}
}
