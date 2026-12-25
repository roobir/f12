package e2e

// HTTP/3 from browsers, and gRPC from end to end.

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/roobir/f12/internal/model"
)

// getH3 requests a site over HTTP/3.
func (r *rig) getH3(host string, config *tls.Config) (int, string, error) {
	r.t.Helper()
	config.InsecureSkipVerify = true
	t := &http3.Transport{TLSClientConfig: config, Dial: func(ctx context.Context, _ string, c *tls.Config, q *quic.Config) (*quic.Conn, error) {
		return quic.DialAddrEarly(ctx, net.JoinHostPort("127.0.0.1", strconv.Itoa(r.https)), c, q)
	}}
	defer t.Close()
	res, err := (&http.Client{Transport: t, Timeout: 5 * time.Second}).Get(r.url(host, "/"))
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	return res.StatusCode, string(body), err
}

func TestHTTP3(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	if res, _ := r.get(r.url("x.test", "/")); !strings.Contains(res.Header.Get("Alt-Svc"), "h3=") {
		t.Errorf("browsers are not told about HTTP/3: %q", res.Header.Get("Alt-Svc"))
	}
	if status, body, err := r.getH3("x.test", &tls.Config{}); err != nil || status != 200 || !strings.HasPrefix(body, "a ") {
		t.Errorf("over HTTP/3: %d %q %v", status, body, err)
	}
	if status, _, err := r.getH3("unknown.test", &tls.Config{}); err != nil || status != 404 {
		t.Errorf("an unknown site over HTTP/3: %d %v", status, err)
	}
}

func TestGRPC(t *testing.T) {
	r := start(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	backend, status := grpc.NewServer(), health.NewServer()
	healthpb.RegisterHealthServer(backend, status)
	go backend.Serve(l)
	t.Cleanup(backend.Stop)
	p := pool("p", model.Member{Address: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Weight: 1, State: model.MemberEnabled})
	p.HTTP2, p.MonitorID = true, "m"
	r.put("monitors", "m", model.Monitor{ID: "m", Name: "m", Kind: "grpc", Interval: 1, Timeout: 1, Rise: 1, Fall: 1})
	r.put("pools", "p", p)
	r.put("sites", "s", r.guarded(site("s", "grpc.test", "p")))
	r.commit()

	conn, err := grpc.NewClient("passthrough:///127.0.0.1:"+strconv.Itoa(r.https), grpc.WithAuthority("grpc.test"),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{InsecureSkipVerify: true, ServerName: "grpc.test"})))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := healthpb.NewHealthClient(conn)
	r.eventually("a gRPC answer", func() bool {
		got, err := client.Check(t.Context(), &healthpb.HealthCheckRequest{})
		return err == nil && got.Status == healthpb.HealthCheckResponse_SERVING
	})
	stream, err := client.Watch(t.Context(), &healthpb.HealthCheckRequest{Service: "later"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []healthpb.HealthCheckResponse_ServingStatus{healthpb.HealthCheckResponse_SERVICE_UNKNOWN, healthpb.HealthCheckResponse_SERVING} {
		if got, err := stream.Recv(); err != nil || got.Status != want {
			t.Fatalf("stream: %v %v instead of %v", got, err, want)
		}
		status.SetServingStatus("later", healthpb.HealthCheckResponse_SERVING)
	}
}
