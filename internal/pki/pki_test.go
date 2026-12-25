package pki

// What a host or an impostor could try with certificates.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"testing"
	"time"
)

func root(t *testing.T) *Root {
	t.Helper()
	r, err := NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	text, err := r.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if r, err = ParseRoot(text); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAHostCannotPretend(t *testing.T) {
	r := root(t)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	csr, _ := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: "someone else"}, DNSNames: []string{ControlName}}, key)
	c, err := r.Host("id", csr)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject.CommonName != "id" || len(c.DNSNames) > 0 || c.IsCA {
		t.Errorf("the request decided about the certificate: %+v", c.Subject)
	}
	if _, err := c.Verify(x509.VerifyOptions{Roots: r.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err == nil {
		t.Error("a host's certificate works for a server")
	}
	if _, err := c.Verify(x509.VerifyOptions{Roots: r.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Error(err)
	}
	csr[len(csr)-1] ^= 1
	if _, err := r.Host("id", csr); err == nil {
		t.Error("a request with a broken signature was accepted")
	}
	weak, _ := rsa.GenerateKey(rand.Reader, 2048)
	other, _ := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, weak)
	if _, err := r.Host("id", other); err == nil {
		t.Error("another kind of key was accepted")
	}
}

func TestAuthorityHasToVouch(t *testing.T) {
	good, evil := root(t), root(t)
	server, err := good.Control()
	if err != nil {
		t.Fatal(err)
	}
	if DueForRenewal(server.Leaf) || !DueForRenewal(&x509.Certificate{NotAfter: time.Now().Add(Lifetime - RenewAfter - time.Hour)}) {
		t.Error("renewal is due at the wrong time")
	}
	state := tls.ConnectionState{PeerCertificates: []*x509.Certificate{server.Leaf, good.Cert}}
	if _, err := Authority(state, Fingerprint(good.Cert)); err != nil {
		t.Error(err)
	}
	impostor, _ := evil.Control()
	// Anyone can append the public certificate of the real authority to a chain.
	state.PeerCertificates = []*x509.Certificate{impostor.Leaf, evil.Cert, good.Cert}
	if _, err := Authority(state, Fingerprint(good.Cert)); err == nil {
		t.Error("an impostor passed by showing the real authority")
	}
}
