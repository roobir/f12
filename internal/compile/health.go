package compile

// Where load balancers ask whether to send traffic to this host.

import (
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	listenerv3 "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	routev3 "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	healthv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/health_check/v3"
	routerv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/router/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
)

// HealthPath answers 200 while this host wants traffic, and 503 as soon as it is about to stop.
const HealthPath = "/health"

// health is a listener of its own, so that a site can never hide it and the internet never sees it.
// It arrives with the settings: a host that has none yet does not answer.
func (c *compiler) health() *listenerv3.Listener {
	exact := &routev3.HeaderMatcher{Name: ":path", HeaderMatchSpecifier: &routev3.HeaderMatcher_StringMatch{
		StringMatch: &matcherv3.StringMatcher{MatchPattern: &matcherv3.StringMatcher_Exact{Exact: HealthPath}}}}
	nothing := &routev3.Route{Match: &routev3.RouteMatch{PathSpecifier: &routev3.RouteMatch_Prefix{Prefix: "/"}}, Action: respond(404, "")}
	return &listenerv3.Listener{Name: "health", Address: address(c.Bind, c.HealthPort, false),
		FilterChains: []*listenerv3.FilterChain{{Name: "health", Filters: []*listenerv3.Filter{c.networkFilter("hcm", &hcmv3.HttpConnectionManager{
			StatPrefix: "health",
			RouteSpecifier: &hcmv3.HttpConnectionManager_RouteConfig{RouteConfig: &routev3.RouteConfiguration{Name: "health",
				VirtualHosts: []*routev3.VirtualHost{{Name: "health", Domains: []string{"*"}, Routes: []*routev3.Route{nothing}}}}},
			HttpFilters: []*hcmv3.HttpFilter{
				c.httpFilter("health", &healthv3.HealthCheck{PassThroughMode: boolean(false), Headers: []*routev3.HeaderMatcher{exact}}),
				c.httpFilter("router", &routerv3.Router{SuppressEnvoyHeaders: true}),
			},
			RequestHeadersTimeout:     secs(5),
			HttpProtocolOptions:       &corev3.Http1ProtocolOptions{AcceptHttp_10: true, DefaultHostForHttp_10: "f12"}, // HAProxy asks like this, without a Host header, unless told otherwise
			CommonHttpProtocolOptions: &corev3.HttpProtocolOptions{IdleTimeout: secs(60)},
		})}}}}
}
