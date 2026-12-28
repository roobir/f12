package compile

// How Envoy finds out whether a server works.

import (
	"encoding/hex"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	sinkv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/health_check/event_sinks/file/v3"
	typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/roobir/f12/internal/model"
)

// checkHost is the name that a check asks for. Left empty, Envoy would send its own name of the pool, which
// apps that only answer to their name refuse.
func (c *compiler) checkHost(m model.Monitor, p model.Pool) string {
	if m.Host != "" {
		return m.Host
	}
	return c.Config.CheckHost(p)
}

func (c *compiler) healthCheck(m model.Monitor, p model.Pool) *corev3.HealthCheck {
	h := &corev3.HealthCheck{Interval: secs(m.Interval), Timeout: secs(m.Timeout), HealthyThreshold: u32(m.Rise), UnhealthyThreshold: u32(m.Fall),
		// Pools without traffic are checked just as often, so the status page is never stale.
		NoTrafficInterval: secs(m.Interval)}
	if c.HealthLog != "" {
		h.EventLogger = []*corev3.TypedExtensionConfig{{Name: "f12.health", TypedConfig: c.pack(&sinkv3.HealthCheckEventFileSink{EventLogPath: c.HealthLog})}}
	}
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
		check := &corev3.HealthCheck_HttpHealthCheck{Path: m.Path, Host: c.checkHost(m, p), Method: method}
		if p.HTTP2 {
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
