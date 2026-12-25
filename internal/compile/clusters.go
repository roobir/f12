package compile

import (
	"encoding/hex"

	clusterv3 "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	upstreamv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/upstreams/http/v3"
	typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/roobir/f12/internal/model"
)

var algorithms = map[string]clusterv3.Cluster_LbPolicy{
	"round_robin": clusterv3.Cluster_ROUND_ROBIN, "least_request": clusterv3.Cluster_LEAST_REQUEST,
	"ring_hash": clusterv3.Cluster_RING_HASH, "maglev": clusterv3.Cluster_MAGLEV, "random": clusterv3.Cluster_RANDOM,
}

func (c *compiler) cluster(p model.Pool) *clusterv3.Cluster {
	connect := p.Limits.ConnectTimeoutS
	if connect == 0 {
		connect = 5
	}
	out := &clusterv3.Cluster{
		Name: clusterName(p.ID), ConnectTimeout: secs(connect), LbPolicy: algorithms[p.Algorithm],
		ClusterDiscoveryType: &clusterv3.Cluster_Type{Type: clusterv3.Cluster_EDS},
		EdsClusterConfig:     &clusterv3.Cluster_EdsClusterConfig{EdsConfig: ads()},
		CommonLbConfig: &clusterv3.Cluster_CommonLbConfig{
			// With every member down, answer 503 instead of trying dead or drained ones.
			HealthyPanicThreshold: &typev3.Percent{Value: 0},
			// Sticky clients may stay on a draining member, never on an offline one.
			OverrideHostStatus: &corev3.HealthStatusSet{Statuses: []corev3.HealthStatus{corev3.HealthStatus_UNKNOWN,
				corev3.HealthStatus_HEALTHY, corev3.HealthStatus_DEGRADED, corev3.HealthStatus_DRAINING}},
		},
		CloseConnectionsOnHostHealthFailure: true,
		TypedExtensionProtocolOptions: map[string]*anypb.Any{
			"envoy.extensions.upstreams.http.v3.HttpProtocolOptions": c.pack(httpOptions(p))},
	}
	if p.UpstreamTLS.Enabled {
		out.TransportSocket = c.upstreamTLS(p)
	}
	if l := p.Limits; l.MaxConnections+l.MaxPending+l.MaxRetries > 0 {
		t := &clusterv3.CircuitBreakers_Thresholds{}
		for dst, n := range map[**wrapperspb.UInt32Value]int{&t.MaxConnections: l.MaxConnections, &t.MaxPendingRequests: l.MaxPending, &t.MaxRetries: l.MaxRetries} {
			if n > 0 {
				*dst = u32(n)
			}
		}
		out.CircuitBreakers = &clusterv3.CircuitBreakers{Thresholds: []*clusterv3.CircuitBreakers_Thresholds{t}}
	}
	if o := p.Outlier; o.Enabled {
		out.OutlierDetection = &clusterv3.OutlierDetection{Consecutive_5Xx: u32(max(o.Errors, 1)),
			ConsecutiveGatewayFailure: u32(max(o.Errors, 1)), EnforcingConsecutiveGatewayFailure: u32(100),
			BaseEjectionTime: secs(max(o.EjectSecs, 1)), MaxEjectionPercent: u32(o.MaxEjectPerc)}
	}
	if m, ok := c.monitors[p.MonitorID]; ok {
		out.HealthChecks = []*corev3.HealthCheck{healthCheck(m, p.HTTP2)}
	}
	return out
}

func httpOptions(p model.Pool) *upstreamv3.HttpProtocolOptions {
	explicit := &upstreamv3.HttpProtocolOptions_ExplicitHttpConfig{ProtocolConfig: &upstreamv3.HttpProtocolOptions_ExplicitHttpConfig_HttpProtocolOptions{
		HttpProtocolOptions: &corev3.Http1ProtocolOptions{}}}
	if p.HTTP2 {
		explicit.ProtocolConfig = &upstreamv3.HttpProtocolOptions_ExplicitHttpConfig_Http2ProtocolOptions{Http2ProtocolOptions: &corev3.Http2ProtocolOptions{}}
	}
	out := &upstreamv3.HttpProtocolOptions{UpstreamProtocolOptions: &upstreamv3.HttpProtocolOptions_ExplicitHttpConfig_{ExplicitHttpConfig: explicit}}
	if p.UpstreamTLS.Enabled {
		out.UpstreamHttpProtocolOptions = &corev3.UpstreamHttpProtocolOptions{
			AutoSni: p.UpstreamTLS.SNI == "", AutoSanValidation: p.UpstreamTLS.Verify}
	}
	return out
}

func healthCheck(m model.Monitor, http2 bool) *corev3.HealthCheck {
	h := &corev3.HealthCheck{Interval: secs(m.Interval), Timeout: secs(m.Timeout), HealthyThreshold: u32(m.Rise), UnhealthyThreshold: u32(m.Fall),
		// Pools without traffic are checked just as often, so the status page is never stale.
		NoTrafficInterval: secs(m.Interval)}
	switch m.Kind {
	case "tcp":
		h.HealthChecker = &corev3.HealthCheck_TcpHealthCheck_{TcpHealthCheck: &corev3.HealthCheck_TcpHealthCheck{}}
	case "grpc":
		h.HealthChecker = &corev3.HealthCheck_GrpcHealthCheck_{GrpcHealthCheck: &corev3.HealthCheck_GrpcHealthCheck{}}
	default:
		method := corev3.RequestMethod(corev3.RequestMethod_value[m.Method])
		if method == corev3.RequestMethod_METHOD_UNSPECIFIED {
			method = corev3.RequestMethod_GET
		}
		check := &corev3.HealthCheck_HttpHealthCheck{Path: m.Path, Host: m.Host, Method: method}
		if http2 {
			check.CodecClientType = typev3.CodecClientType_HTTP2
		}
		ranges, _ := model.ParseStatuses(m.Statuses) // validated before compiling
		for _, r := range ranges {
			check.ExpectedStatuses = append(check.ExpectedStatuses, &typev3.Int64Range{Start: int64(r.From), End: int64(r.To) + 1})
		}
		if m.Contains != "" {
			check.Receive = []*corev3.HealthCheck_Payload{{Payload: &corev3.HealthCheck_Payload_Text{Text: hex.EncodeToString([]byte(m.Contains))}}}
			check.ResponseBufferSize = wrapperspb.UInt64(64 << 10)
		}
		h.HealthChecker = &corev3.HealthCheck_HttpHealthCheck_{HttpHealthCheck: check}
	}
	return h
}
