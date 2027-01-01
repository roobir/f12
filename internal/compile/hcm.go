package compile

import (
	"slices"

	"google.golang.org/protobuf/proto"

	mutationv3 "github.com/envoyproxy/go-control-plane/envoy/config/common/mutation_rules/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	listenerv3 "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	h2mv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/header_to_metadata/v3"
	limitv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/local_ratelimit/v3"
	luav3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/lua/v3"
	rbacv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/rbac/v3"
	routerv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/router/v3"
	sessionv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/stateful_session/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	earlyv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/http/early_header_mutation/header_mutation/v3"
	xffv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/http/original_ip_detection/xff/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"

	"github.com/roobir/f12/plugins/rewrite"
)

// Filter names double as per-route configuration keys.
const (
	filterListed  = "f12.listed"
	filterRBAC    = "f12.allow_from"
	filterLimit   = "f12.limit"
	filterTrial   = "f12.waf_trial" // new firewall rules that only report
	filterWAF     = "f12.waf"
	filterSignIn  = "f12.sign_in"
	filterClaims  = "f12.claims"
	filterMembers = "f12.members"
	filterCookies = "f12.cookies"
	filterScript  = "f12.script"
	filterHost    = "f12.host"
	filterSeal    = "f12.persistence_seal"
	filterSession = "f12.persistence"
	filterRewrite = "f12.rewrite"
)

// hcm is the HTTP connection manager for one route table. Every filter is inert until a
// site's per-route configuration switches it on.
func (c *compiler) hcm(routes string, quic bool) *listenerv3.Filter {
	m := &hcmv3.HttpConnectionManager{
		StatPrefix:     "f12",
		RouteSpecifier: &hcmv3.HttpConnectionManager_Rds{Rds: &hcmv3.Rds{ConfigSource: ads(), RouteConfigName: routes}},
		HttpFilters: slices.Concat(c.reputationFilters(), []*hcmv3.HttpFilter{c.httpFilter(filterRBAC, &rbacv3.RBAC{}),
			c.httpFilter(filterLimit, &limitv3.LocalRateLimit{StatPrefix: "f12"})}, c.wafFilters(), c.signInFilters(), []*hcmv3.HttpFilter{
			// After everything that keeps visitors out, so that no script can let them in.
			c.httpFilter(filterScript, &luav3.Lua{DefaultSourceCode: inline("-- inactive"), ClearRouteCache: boolean(false),
				StatPrefix: "script"}),
			c.httpFilter(filterHost, &h2mv3.Config{}),
			// Opens the cookie for the next filter, and seals what that one sets, as answers pass in reverse order.
			c.sealing(),
			c.httpFilter(filterSession, &sessionv3.StatefulSession{}),
			// Without ClearRouteCache false, Envoy would choose a site again by the rewritten hostname, and
			// so send a request past the access rules of the site that was chosen first.
			c.httpFilter(filterRewrite, &luav3.Lua{DefaultSourceCode: inline("-- inactive"), ClearRouteCache: boolean(false),
				SourceCodes: map[string]*corev3.DataSource{"rewrite": inline(rewrite.Script)}}),
			c.httpFilter("router", &routerv3.Router{SuppressEnvoyHeaders: true}),
		}),
		NormalizePath:         boolean(true),
		LocalReplyConfig:      c.blockedReplies(),
		AccessLog:             c.requestLog(),
		RequestHeadersTimeout: secs(15),
		StreamIdleTimeout:     secs(300),
		StripPortMode:         &hcmv3.HttpConnectionManager_StripAnyHostPort{StripAnyHostPort: true},
		UpgradeConfigs:        []*hcmv3.HttpConnectionManager_UpgradeConfig{{UpgradeType: "websocket"}},
		CommonHttpProtocolOptions: &corev3.HttpProtocolOptions{IdleTimeout: secs(3600),
			// Many apps read X_Name as X-Name, so a visitor could otherwise send headers that F12 removes.
			HeadersWithUnderscoresAction: corev3.HttpProtocolOptions_DROP_HEADER},
		Http2ProtocolOptions: &corev3.Http2ProtocolOptions{MaxConcurrentStreams: u32(128),
			InitialStreamWindowSize: u32(256 << 10), InitialConnectionWindowSize: u32(1 << 20)},
		// No client address counts as "internal": LAN clients must not send x-envoy-* controls.
		InternalAddressConfig:         &hcmv3.HttpConnectionManager_InternalAddressConfig{CidrRanges: cidrs([]string{"192.0.2.255/32"})},
		EarlyHeaderMutationExtensions: []*corev3.TypedExtensionConfig{{Name: "sanitize", TypedConfig: c.pack(sanitize(len(c.Config.Settings.TrustedProxies) > 0))}},
	}
	if quic {
		m.CodecType = hcmv3.HttpConnectionManager_HTTP3
		m.Http3ProtocolOptions = &corev3.Http3ProtocolOptions{}
	}
	if trusted := cidrs(c.Config.Settings.TrustedProxies); len(trusted) > 0 {
		m.UseRemoteAddress = boolean(false)
		m.OriginalIpDetectionExtensions = []*corev3.TypedExtensionConfig{{Name: "xff", TypedConfig: c.pack(&xffv3.XffConfig{
			XffTrustedCidrs: &xffv3.XffTrustedCidrs{Cidrs: trusted}, SkipXffAppend: boolean(true)})}}
	} else {
		m.UseRemoteAddress = boolean(true)
		m.SkipXffAppend = true
	}
	return c.networkFilter("http", m)
}

// sanitize runs before every filter: it drops client-sent proxy controls and records the
// hostname the client asked for, replacing any X-Forwarded-Host it tried to supply.
func sanitize(behindProxy bool) *earlyv3.HeaderMutation {
	out := []*mutationv3.HeaderMutation{{Action: &mutationv3.HeaderMutation_Append{Append: setHeader("x-forwarded-host", "%REQ(:AUTHORITY)%")}}}
	for _, prefix := range []string{"x-envoy-", "x-f12-", identityHeaders} {
		out = append(out, &mutationv3.HeaderMutation{Action: &mutationv3.HeaderMutation_RemoveOnMatch_{RemoveOnMatch: &mutationv3.HeaderMutation_RemoveOnMatch{
			KeyMatcher: &matcherv3.StringMatcher{MatchPattern: &matcherv3.StringMatcher_Prefix{Prefix: prefix}}}}})
	}
	names := borrowed
	if !behindProxy {
		names = slices.Concat(borrowed, addresses)
	}
	for _, name := range names {
		out = append(out, &mutationv3.HeaderMutation{Action: &mutationv3.HeaderMutation_Remove{Remove: name}})
	}
	// Behind another proxy Envoy would keep the ID that a visitor made up, and support IDs have to be its own.
	out = append(out, &mutationv3.HeaderMutation{Action: &mutationv3.HeaderMutation_Remove{Remove: "x-request-id"}})
	return &earlyv3.HeaderMutation{Mutations: out}
}

func (c *compiler) httpFilter(name string, m proto.Message) *hcmv3.HttpFilter {
	return &hcmv3.HttpFilter{Name: name, ConfigType: &hcmv3.HttpFilter_TypedConfig{TypedConfig: c.pack(m)}}
}

func inline(s string) *corev3.DataSource {
	return &corev3.DataSource{Specifier: &corev3.DataSource_InlineString{InlineString: s}}
}
