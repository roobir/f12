package e2e

// Sites that only open with a client certificate, and every way around that we know of.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
)

// clientCA makes an authority and a certificate from it.
func clientCA(t *testing.T) (ca string, client tls.Certificate) {
	t.Helper()
	newKey := func() *ecdsa.PrivateKey {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	rootKey, key := newKey(), newKey()
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "clients"}, NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "anna"}, NotBefore: root.NotBefore, NotAfter: root.NotAfter,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, root, &key.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER})), tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: key}
}

func TestClientCertificateIsRequired(t *testing.T) {
	r := start(t)
	ca, good := clientCA(t)
	_, stranger := clientCA(t)
	r.put("pools", "p", pool("p", member(t, named(t, "inside"))))
	r.put("pools", "q", pool("q", member(t, named(t, "public"))))
	r.put("tls", "strict", model.TLSProfile{ID: "strict", Name: "strict", MinVersion: "1.2", ClientCAPEM: ca})
	locked := site("locked", "locked.test", "p")
	locked.TLSID = "strict"
	r.put("sites", "locked", locked)
	r.put("sites", "open", site("open", "open.test", "q"))
	r.commit()

	// ask opens a connection for one name and asks it for another.
	ask := func(name, host string, certs ...tls.Certificate) (int, string) {
		c := r.client()
		transport := c.Transport.(*http.Transport)
		transport.TLSClientConfig.ServerName, transport.TLSClientConfig.Certificates = name, certs
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, r.url(name, "/"), nil)
		req.Host = host
		res, err := c.Do(req)
		if err != nil {
			return 0, ""
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(body)
	}
	if status, body := ask("locked.test", "locked.test", good); status != 200 || !strings.HasPrefix(body, "inside ") {
		t.Errorf("with a certificate: %d %q", status, body)
	}
	if status, body := ask("open.test", "open.test"); status != 200 || !strings.HasPrefix(body, "public ") {
		t.Errorf("the open site: %d %q", status, body)
	}
	for what, got := range map[string]func() (int, string){
		"no certificate":            func() (int, string) { return ask("locked.test", "locked.test") },
		"another authority":         func() (int, string) { return ask("locked.test", "locked.test", stranger) },
		"the name of the open site": func() (int, string) { return ask("open.test", "locked.test") },
		"a name in capitals":        func() (int, string) { return ask("open.test", "LOCKED.test") },
		"a name with a dot":         func() (int, string) { return ask("open.test", "locked.test.") },
		"a name nobody serves":      func() (int, string) { return ask("nobody.test", "locked.test") },
		"plain HTTP": func() (int, string) {
			res, body := r.get("http://locked.test:" + strconv.Itoa(r.http))
			return res.StatusCode, body
		},
		"HTTP/3 without certificate": func() (int, string) { s, b, _ := r.getH3("locked.test", &tls.Config{}); return s, b },
		"HTTP/3, another authority": func() (int, string) {
			s, b, _ := r.getH3("locked.test", &tls.Config{Certificates: []tls.Certificate{stranger}})
			return s, b
		},
		"HTTP/3, name of the open one": func() (int, string) {
			s, b, _ := r.getH3("locked.test", &tls.Config{ServerName: "open.test"})
			return s, b
		},
	} {
		if status, body := got(); status == 200 || strings.HasPrefix(body, "inside") {
			t.Errorf("%s opened the locked site: %d %q", what, status, body)
		}
	}
	if status, body, err := r.getH3("locked.test", &tls.Config{Certificates: []tls.Certificate{good}}); status != 200 || !strings.HasPrefix(body, "inside ") {
		t.Errorf("HTTP/3 with a certificate: %d %q %v", status, body, err)
	}
}
