package served

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/roobir/f12/internal/certs"
)

func TestLook(t *testing.T) {
	one, two := pair(t, "one.test"), pair(t, "*.two.test")
	s := httptest.NewUnstartedServer(http.NotFoundHandler())
	s.TLS = &tls.Config{ClientAuth: tls.RequireAnyClientCert, MaxVersion: tls.VersionTLS12, GetCertificate: func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if h.ServerName == "one.test" {
			return &one, nil
		}
		return &two, nil
	}}
	s.StartTLS()
	defer s.Close()
	got := Look(t.Context(), s.Listener.Addr().String(), []string{"one.test", "*.two.test", "192.0.2.1"})
	if got["one.test"] != certs.Fingerprint(one.Certificate[0]) || got["*.two.test"] != certs.Fingerprint(two.Certificate[0]) || got["192.0.2.1"] == "" {
		t.Errorf("%v", got)
	}
	s.Close()
	if got := Look(t.Context(), s.Listener.Addr().String(), []string{"one.test"}); len(got) != 1 || got["one.test"] != "" {
		t.Errorf("nobody answers, and yet: %v", got)
	}
}

func TestAddress(t *testing.T) {
	for bind, want := range map[string]string{"": "127.0.0.1:443", "::": "127.0.0.1:443", "0.0.0.0": "127.0.0.1:443", "192.0.2.1": "192.0.2.1:443", "2001:db8::1": "[2001:db8::1]:443"} {
		if got := Address(bind, 443); got != want {
			t.Errorf("%q: %s", bind, got)
		}
	}
}

func pair(t *testing.T, name string) tls.Certificate {
	t.Helper()
	p, err := certs.SelfSigned(name)
	if err != nil {
		t.Fatal(err)
	}
	c, err := tls.X509KeyPair(p.Chain, p.Key)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
