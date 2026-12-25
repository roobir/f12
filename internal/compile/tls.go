package compile

import (
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	quicv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/quic/v3"
	tlsv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/tls/v3"
	"google.golang.org/protobuf/proto"

	"github.com/roobir/f12/internal/model"
)

func inlineBytes(b []byte) *corev3.DataSource {
	return &corev3.DataSource{Specifier: &corev3.DataSource_InlineBytes{InlineBytes: b}}
}

func secretName(certID string) string { return "cert-" + certID }

func secret(cert Certificate) *tlsv3.Secret {
	return &tlsv3.Secret{Name: secretName(cert.ID), Type: &tlsv3.Secret_TlsCertificate{TlsCertificate: &tlsv3.TlsCertificate{
		CertificateChain: inlineBytes(cert.Chain), PrivateKey: inlineBytes(cert.Key)}}}
}

// downstreamTLS lists every certificate on every chain and lets Envoy choose by SNI. A new
// site under an existing wildcard therefore changes no listener.
func (c *compiler) downstreamTLS(p model.TLSProfile, quic bool) *corev3.TransportSocket {
	ctx := &tlsv3.CommonTlsContext{AlpnProtocols: []string{"h2", "http/1.1"}, TlsParams: &tlsv3.TlsParameters{
		TlsMinimumProtocolVersion: tlsv3.TlsParameters_TLSv1_2, TlsMaximumProtocolVersion: tlsv3.TlsParameters_TLSv1_3, CipherSuites: p.Ciphers}}
	if quic || p.MinVersion == "1.3" {
		ctx.TlsParams.TlsMinimumProtocolVersion = tlsv3.TlsParameters_TLSv1_3
	}
	for _, cert := range c.Certs {
		ctx.TlsCertificateSdsSecretConfigs = append(ctx.TlsCertificateSdsSecretConfigs,
			&tlsv3.SdsSecretConfig{Name: secretName(cert.ID), SdsConfig: ads()})
	}
	down := &tlsv3.DownstreamTlsContext{CommonTlsContext: ctx}
	if p.ClientCAPEM != "" {
		down.RequireClientCertificate = boolean(true)
		ctx.ValidationContextType = &tlsv3.CommonTlsContext_ValidationContext{ValidationContext: &tlsv3.CertificateValidationContext{
			TrustedCa: inline(p.ClientCAPEM)}}
	}
	if quic {
		ctx.AlpnProtocols = []string{"h3"}
		return c.socket("quic", &quicv3.QuicDownstreamTransport{DownstreamTlsContext: down})
	}
	return c.socket("tls", down)
}

// upstreamTLS connects to HTTPS backends. Per request, auto_sni replaces the SNI set here with
// the rewritten Host; the fixed value is what health checks and TCP sites use.
func (c *compiler) upstreamTLS(p model.Pool) *corev3.TransportSocket {
	// Without this, Envoy would offer servers nothing newer than TLS 1.2.
	ctx := &tlsv3.CommonTlsContext{TlsParams: &tlsv3.TlsParameters{
		TlsMinimumProtocolVersion: tlsv3.TlsParameters_TLSv1_2, TlsMaximumProtocolVersion: tlsv3.TlsParameters_TLSv1_3}}
	if p.HTTP2 {
		ctx.AlpnProtocols = []string{"h2"}
	}
	if p.UpstreamTLS.Verify {
		// Envoy also has a setting for the authorities of its system, system_root_certs, but ignores it.
		ca := &corev3.DataSource{Specifier: &corev3.DataSource_Filename{Filename: c.Roots}}
		if p.UpstreamTLS.CAPEM != "" {
			ca = inline(p.UpstreamTLS.CAPEM)
		}
		ctx.ValidationContextType = &tlsv3.CommonTlsContext_ValidationContext{ValidationContext: &tlsv3.CertificateValidationContext{TrustedCa: ca}}
	}
	sni := p.UpstreamTLS.SNI
	if sni == "" {
		sni = c.monitors[p.MonitorID].Host
	}
	return c.socket("tls", &tlsv3.UpstreamTlsContext{Sni: sni, CommonTlsContext: ctx})
}

func (c *compiler) socket(name string, m proto.Message) *corev3.TransportSocket {
	return &corev3.TransportSocket{Name: name, ConfigType: &corev3.TransportSocket_TypedConfig{TypedConfig: c.pack(m)}}
}
