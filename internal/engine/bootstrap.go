package engine

import (
	"encoding/json"
	"time"
)

// PingEvery is how often Envoy checks that f12 still answers. The server has to allow that many pings.
const PingEvery = 30 * time.Second

// bootstrap is the only configuration Envoy reads from disk; everything else arrives over xDS.
func bootstrap(o Options, admin string) ([]byte, error) {
	type m = map[string]any
	type l = []any
	return json.Marshal(m{
		"node":  m{"id": o.Node, "cluster": "f12"},
		"admin": m{"address": m{"pipe": m{"path": admin, "mode": 0o600}}},
		"dynamic_resources": m{
			"ads_config": m{"api_type": "GRPC", "transport_api_version": "V3", "grpc_services": l{m{"envoy_grpc": m{"cluster_name": "f12"}}}},
			"cds_config": m{"ads": m{}, "resource_api_version": "V3"},
			"lds_config": m{"ads": m{}, "resource_api_version": "V3"},
		},
		"static_resources": m{"clusters": l{m{
			"name": "f12", "type": "STATIC", "connect_timeout": "1s",
			"load_assignment": m{"cluster_name": "f12", "endpoints": l{m{"lb_endpoints": l{m{"endpoint": m{"address": m{"pipe": m{"path": o.XDSSocket}}}}}}}},
			"typed_extension_protocol_options": m{"envoy.extensions.upstreams.http.v3.HttpProtocolOptions": m{
				"@type":                "type.googleapis.com/envoy.extensions.upstreams.http.v3.HttpProtocolOptions",
				"explicit_http_config": m{"http2_protocol_options": m{"connection_keepalive": m{"interval": PingEvery.String(), "timeout": "5s"}}}}},
		}}},
		// By default, Envoy encrypts sign-in cookies in an old way that can be attacked (CVE-2026-47775).
		// Use the new one, and accept nothing else.
		"layered_runtime": m{"layers": l{m{"name": "f12", "static_layer": m{
			"envoy.reloadable_features.oauth2_use_gcm_encryption":        true,
			"envoy.reloadable_features.oauth2_legacy_cbc_decrypt_compat": false}}}},
		// Refuse new work before memory runs out instead of being killed mid-request.
		"overload_manager": m{"resource_monitors": l{m{"name": "envoy.resource_monitors.global_downstream_max_connections",
			"typed_config": m{"@type": "type.googleapis.com/envoy.extensions.resource_monitors.downstream_connections.v3.DownstreamConnectionsConfig",
				"max_active_downstream_connections": 50000}}}},
	})
}
