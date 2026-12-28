package probe

import (
	"encoding/pem"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/roobir/f12/internal/model"
)

func pool(t *testing.T, address string) model.Pool {
	t.Helper()
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(port)
	return model.Pool{ID: "p", Members: []model.Member{{Address: host, Port: n}, {Address: "192.0.2.1", Port: 1, State: model.MemberOffline}}}
}

func app(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/slow":
		time.Sleep(1500 * time.Millisecond)
	case r.URL.Path == "/away":
		http.Redirect(w, r, "/", http.StatusFound)
	case r.Host != "app.example.com":
		w.WriteHeader(http.StatusBadRequest)
	default:
		io.WriteString(w, "ready")
	}
}

func TestHTTP(t *testing.T) {
	plain, secure := httptest.NewServer(http.HandlerFunc(app)), httptest.NewTLSServer(http.HandlerFunc(app))
	t.Cleanup(plain.Close) // later than defer, which would not wait for the parallel tests
	t.Cleanup(secure.Close)
	ca := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: secure.Certificate().Raw}))
	site := &model.Config{Sites: []model.Site{{Enabled: true, Kind: model.KindHTTP, PoolID: "p", Hostnames: []string{"app.example.com"}}}}
	for name, c := range map[string]struct {
		config *model.Config
		check  model.Monitor
		tls    *model.UpstreamTLS
		want   string
	}{
		"the name of the site":     {config: site, check: model.Monitor{Path: "/"}},
		"no site":                  {check: model.Monitor{Path: "/"}, want: "it answered 400 instead of 200"},
		"a name of its own":        {check: model.Monitor{Path: "/", Host: "app.example.com"}},
		"the text":                 {config: site, check: model.Monitor{Path: "/", Contains: "ready"}},
		"another text":             {config: site, check: model.Monitor{Path: "/", Contains: "fine"}, want: "it answered 200, but without the expected text"},
		"a redirect":               {config: site, check: model.Monitor{Path: "/away"}, want: "it answered 302 instead of 200"},
		"too slow":                 {config: site, check: model.Monitor{Path: "/slow"}, want: "no answer within 1 s"},
		"HTTPS, checked":           {config: site, check: model.Monitor{Path: "/"}, tls: &model.UpstreamTLS{Enabled: true, Verify: true, CAPEM: ca}},
		"HTTPS, unknown authority": {config: site, check: model.Monitor{Path: "/"}, tls: &model.UpstreamTLS{Enabled: true, Verify: true}, want: "no connection: "},
		"HTTPS, not checked":       {config: site, check: model.Monitor{Path: "/"}, tls: &model.UpstreamTLS{Enabled: true}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := plain
			if c.tls != nil {
				server = secure
			}
			p := pool(t, server.Listener.Addr().String())
			if c.tls != nil {
				p.UpstreamTLS = *c.tls
			}
			if c.config == nil {
				c.config = &model.Config{}
			}
			c.check.Timeout = 1
			got := Pool(t.Context(), c.config, p, c.check)
			if len(got) != 1 {
				t.Fatalf("asked %d servers", len(got))
			}
			if (c.want == "") != (got[0].Problem == "") || !strings.HasPrefix(got[0].Problem, c.want) {
				t.Errorf("%q, want %q", got[0].Problem, c.want)
			}
		})
	}
}

func TestConnectionAndGRPC(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server, state := grpc.NewServer(), health.NewServer()
	healthv1.RegisterHealthServer(server, state)
	go server.Serve(l)
	defer server.Stop()
	p := pool(t, l.Addr().String())
	ask := func(kind string) string {
		return Pool(t.Context(), &model.Config{}, p, model.Monitor{Kind: kind, Timeout: 2})[0].Problem
	}
	if got := ask("tcp") + ask("grpc"); got != "" {
		t.Error(got)
	}
	state.SetServingStatus("", healthv1.HealthCheckResponse_NOT_SERVING)
	if got := ask("grpc"); !strings.Contains(got, "does not report") {
		t.Errorf("a service that is not ready: %q", got)
	}
	server.Stop()
	if got := ask("tcp"); !strings.HasPrefix(got, "no connection: ") {
		t.Errorf("a closed port: %q", got)
	}
}

// Some networks have a DNS server that answers for every name, so this does not ask one.
func TestAnUnknownNameIsSaid(t *testing.T) {
	err := &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: "app", IsNotFound: true}}
	if got := reason(err); !strings.Contains(got, "DNS") {
		t.Error(got)
	}
}
