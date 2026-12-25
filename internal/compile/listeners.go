package compile

import (
	"google.golang.org/protobuf/proto"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	listenerv3 "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	tlsinspectorv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/listener/tls_inspector/v3"
	rbacnetv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/rbac/v3"
	tcpv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/tcp_proxy/v3"

	"github.com/roobir/f12/internal/model"
)

func (c *compiler) listeners(out *Output) {
	groups := c.groups()
	out.Routes = append(out.Routes, c.plainRoutes(groups))
	out.Listeners = append(out.Listeners, &listenerv3.Listener{
		Name: "http", Address: address(c.Bind, c.HTTPPort, false),
		FilterChains: []*listenerv3.FilterChain{{Name: "http", Filters: []*listenerv3.Filter{c.hcm("http", false)}}},
	})

	https := &listenerv3.Listener{Name: "https", Address: address(c.Bind, c.HTTPSPort, false),
		ListenerFilters: []*listenerv3.ListenerFilter{{Name: "tls_inspector",
			ConfigType: &listenerv3.ListenerFilter_TypedConfig{TypedConfig: c.pack(&tlsinspectorv3.TlsInspector{})}}}}
	quic := &listenerv3.Listener{Name: "https-quic", Address: address(c.Bind, c.HTTPSPort, true),
		UdpListenerConfig: &listenerv3.UdpListenerConfig{QuicOptions: &listenerv3.QuicProtocolOptions{},
			DownstreamSocketConfig: &corev3.UdpSocketConfig{PreferGro: boolean(true)}}}
	for i, g := range groups {
		out.Routes = append(out.Routes, c.routes(g.name, "https", g.sites, foreign(groups, g.name)))
		if i == 0 {
			https.DefaultFilterChain = c.tlsChain(g, nil, false)
			quic.DefaultFilterChain = c.tlsChain(g, nil, true)
			if names := c.overlapped(groups); len(names) > 0 {
				https.FilterChains = append(https.FilterChains, c.tlsChain(g, names, false))
				quic.FilterChains = append(quic.FilterChains, c.tlsChain(g, names, true))
			}
			continue
		}
		https.FilterChains = append(https.FilterChains, c.tlsChain(g, g.names, false))
		quic.FilterChains = append(quic.FilterChains, c.tlsChain(g, g.names, true))
	}
	for _, s := range c.Config.Sites {
		if !s.Enabled {
			continue
		}
		switch s.Kind {
		case model.KindPassthrough:
			https.FilterChains = append(https.FilterChains, &listenerv3.FilterChain{Name: "passthrough-" + s.ID,
				FilterChainMatch: &listenerv3.FilterChainMatch{ServerNames: s.Hostnames}, Filters: c.tcpFilters(s)})
		case model.KindTCP:
			out.Listeners = append(out.Listeners, &listenerv3.Listener{Name: "tcp-" + s.ID, Address: address(c.Bind, s.Port, false),
				FilterChains: []*listenerv3.FilterChain{{Name: "tcp", Filters: c.tcpFilters(s)}}})
		}
	}
	out.Listeners = append(out.Listeners, https)
	if c.HealthPort > 0 {
		out.Listeners = append(out.Listeners, c.health())
	}
	if c.Config.Settings.HTTP3 {
		out.Listeners = append(out.Listeners, quic)
	}
}

func (c *compiler) tlsChain(g group, names []string, quic bool) *listenerv3.FilterChain {
	name := g.name
	var match *listenerv3.FilterChainMatch
	if names != nil {
		name += "-named"
		match = &listenerv3.FilterChainMatch{ServerNames: names}
	}
	return &listenerv3.FilterChain{Name: name, FilterChainMatch: match, TransportSocket: c.downstreamTLS(g.profile, quic),
		Filters: []*listenerv3.Filter{c.hcm(g.name, quic)}}
}

func (c *compiler) tcpFilters(s model.Site) (out []*listenerv3.Filter) {
	if len(s.AllowFrom) > 0 {
		out = append(out, c.networkFilter("rbac", &rbacnetv3.RBAC{StatPrefix: "site_" + s.ID, Rules: allowOnly(s.AllowFrom)}))
	}
	idle := s.IdleSecs
	if idle == 0 {
		idle = 3600
	}
	return append(out, c.networkFilter("tcp_proxy", &tcpv3.TcpProxy{StatPrefix: "site_" + s.ID, IdleTimeout: secs(idle),
		ClusterSpecifier: &tcpv3.TcpProxy_Cluster{Cluster: clusterName(s.PoolID)}}))
}

func (c *compiler) networkFilter(name string, m proto.Message) *listenerv3.Filter {
	return &listenerv3.Filter{Name: name, ConfigType: &listenerv3.Filter_TypedConfig{TypedConfig: c.pack(m)}}
}

// PoolPrefix marks the Envoy clusters that are pools.
const PoolPrefix = "pool-"

func clusterName(poolID string) string { return PoolPrefix + poolID }
