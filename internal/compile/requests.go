package compile

// Telling F12 about requests: about every one for the syslog export, and otherwise only about those from
// listed addresses, so that other visitors cost nothing. It goes over the connection that brings the settings.

import (
	accesslogv3 "github.com/envoyproxy/go-control-plane/envoy/config/accesslog/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	grpclogv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/access_loggers/grpc/v3"
	matcherv3 "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/model"
)

// ownCluster is F12 itself, in the file that Envoy starts with.
const ownCluster = "f12"

func (c *compiler) requestLog() []*accesslogv3.AccessLog {
	if !c.Requests && !c.Config.Settings.CrowdSec.On() {
		return nil
	}
	out := &accesslogv3.AccessLog{Name: "f12.requests", ConfigType: &accesslogv3.AccessLog_TypedConfig{TypedConfig: c.pack(&grpclogv3.HttpGrpcAccessLogConfig{
		CommonConfig: &grpclogv3.CommonGrpcAccessLogConfig{LogName: "requests", TransportApiVersion: corev3.ApiVersion_V3, BufferFlushInterval: secs(1),
			GrpcService: &corev3.GrpcService{TargetSpecifier: &corev3.GrpcService_EnvoyGrpc_{EnvoyGrpc: &corev3.GrpcService_EnvoyGrpc{ClusterName: ownCluster}}}}})}}
	if !c.Requests {
		out.Filter = c.onlyListed()
	}
	return []*accesslogv3.AccessLog{out}
}

// onlyListed looks at the note that the filter for listed addresses leaves about its decision.
func (c *compiler) onlyListed() *accesslogv3.AccessLogFilter {
	key := access.WatchedKey
	if c.Config.Settings.CrowdSec.Mode == model.CrowdSecBlock {
		key = access.BlockedKey
	}
	return &accesslogv3.AccessLogFilter{FilterSpecifier: &accesslogv3.AccessLogFilter_MetadataFilter{MetadataFilter: &accesslogv3.MetadataFilter{
		MatchIfKeyNotFound: boolean(false),
		Matcher: &matcherv3.MetadataMatcher{Filter: access.Notes,
			Path:  []*matcherv3.MetadataMatcher_PathSegment{{Segment: &matcherv3.MetadataMatcher_PathSegment_Key{Key: key}}},
			Value: &matcherv3.ValueMatcher{MatchPattern: &matcherv3.ValueMatcher_PresentMatch{PresentMatch: true}}},
	}}}
}
