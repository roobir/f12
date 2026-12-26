package compile

// Telling F12 about every request, for the syslog export. It goes over the connection that brings the settings.

import (
	accesslogv3 "github.com/envoyproxy/go-control-plane/envoy/config/accesslog/v3"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	grpclogv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/access_loggers/grpc/v3"
)

// ownCluster is F12 itself, in the file that Envoy starts with.
const ownCluster = "f12"

func (c *compiler) requestLog() []*accesslogv3.AccessLog {
	if !c.Requests {
		return nil
	}
	return []*accesslogv3.AccessLog{{Name: "f12.requests", ConfigType: &accesslogv3.AccessLog_TypedConfig{TypedConfig: c.pack(&grpclogv3.HttpGrpcAccessLogConfig{
		CommonConfig: &grpclogv3.CommonGrpcAccessLogConfig{LogName: "requests", TransportApiVersion: corev3.ApiVersion_V3, BufferFlushInterval: secs(1),
			GrpcService: &corev3.GrpcService{TargetSpecifier: &corev3.GrpcService_EnvoyGrpc_{EnvoyGrpc: &corev3.GrpcService_EnvoyGrpc{ClusterName: ownCluster}}}}})}}}
}
