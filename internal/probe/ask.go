package probe

// The three kinds of checks.

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/roobir/f12/internal/live"
)

// maxBody is as much as Envoy looks at for the expected text.
const maxBody = 64 << 10

// dial opens a connection with the encryption of the pool.
func (a asker) dial(ctx context.Context, server string) (net.Conn, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", server)
	if err != nil || !a.pool.UpstreamTLS.Enabled {
		return conn, err
	}
	config, err := a.tls()
	if err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	secure := tls.Client(conn, config)
	if err := secure.HandshakeContext(ctx); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return secure, nil
}

// tls checks what Envoy checks: who signed the certificate, but for a health check not its name.
func (a asker) tls() (*tls.Config, error) {
	config := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: a.name, InsecureSkipVerify: true} //nolint:gosec // verified below, if the pool wants it
	if a.pool.HTTP2 {
		config.NextProtos = []string{"h2"}
	}
	if !a.pool.UpstreamTLS.Verify {
		return config, nil
	}
	var roots *x509.CertPool // nil means those of the system
	if pem := a.pool.UpstreamTLS.CAPEM; pem != "" {
		roots = x509.NewCertPool()
		if !roots.AppendCertsFromPEM([]byte(pem)) {
			return nil, errors.New("the trusted CA of the pool has no PEM certificate")
		}
	}
	config.VerifyConnection = func(s tls.ConnectionState) error {
		between := x509.NewCertPool()
		for _, c := range s.PeerCertificates[1:] {
			between.AddCert(c)
		}
		_, err := s.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: roots, Intermediates: between})
		return err
	}
	return config, nil
}

func (a asker) http(ctx context.Context, r *Result) (*live.Fault, error) {
	method := a.check.Method
	if method == "" {
		method = http.MethodGet
	}
	// The connection has its encryption already, so for the client this is always plain HTTP.
	req, err := http.NewRequestWithContext(ctx, method, "http://"+r.Server+a.check.Path, nil)
	if err != nil {
		return nil, err
	}
	req.Host = a.host
	req.Header.Set("User-Agent", "Envoy/HC") // some apps answer checks differently
	protocols := &http.Protocols{}
	protocols.SetHTTP1(!a.pool.HTTP2)
	protocols.SetUnencryptedHTTP2(a.pool.HTTP2)
	client := &http.Transport{Protocols: protocols, DisableCompression: true, DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, server string) (net.Conn, error) { return a.dial(ctx, server) }}
	defer client.CloseIdleConnections()
	res, err := client.RoundTrip(req) // like Envoy, without following redirects
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	r.Status = res.StatusCode
	if !a.check.Accepts(res.StatusCode) {
		return &live.Fault{Kind: live.FaultAnswer, Status: res.StatusCode}, nil
	}
	if a.check.Contains == "" {
		return nil, nil
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(body, []byte(a.check.Contains)) {
		return &live.Fault{Kind: live.FaultAnswer, Status: res.StatusCode}, nil
	}
	return nil, nil
}

func (a asker) grpc(ctx context.Context, server string) (*live.Fault, error) {
	conn, err := grpc.NewClient("passthrough:///"+server, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithAuthority(a.host),
		grpc.WithContextDialer(a.dial))
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	res, err := healthv1.NewHealthClient(conn).Check(ctx, &healthv1.HealthCheckRequest{})
	if err != nil {
		return nil, err
	}
	if res.GetStatus() != healthv1.HealthCheckResponse_SERVING {
		return &live.Fault{Kind: live.FaultAnswer}, nil
	}
	return nil, nil
}
