package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"slices"
	"strings"
	"testing"
	"time"
)

// authority signs requests as a certificate authority would.
type authority struct {
	key  *ecdsa.PrivateKey
	cert *x509.Certificate
	pem  []byte
}

func newAuthority(t *testing.T) *authority {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	c := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}, IsCA: true, BasicConstraintsValid: true,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &authority{key, c, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
}

// below makes an authority that this one vouches for.
func (a *authority) below(t *testing.T, name string) *authority {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	c := *a.cert
	c.Subject = pkix.Name{CommonName: name}
	der, err := x509.CreateCertificate(rand.Reader, &c, a.cert, &key.PublicKey, a.key)
	if err != nil {
		t.Fatal(err)
	}
	return &authority{key, &c, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})}
}

func (a *authority) sign(t *testing.T, csr string) []byte {
	t.Helper()
	block, _ := pem.Decode([]byte(csr))
	r, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil || r.CheckSignature() != nil {
		t.Fatalf("the request is not valid: %v", err)
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: big.NewInt(2), Subject: r.Subject, DNSNames: r.DNSNames,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}, a.cert, r.PublicKey, a.key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestRequestIsSignedAndCompleted(t *testing.T) {
	ca := newAuthority(t)
	who := Subject{Organization: "Example Bank", Locality: "Dubai", Country: "AE"}
	names := []string{"pay.example.com", "www.pay.example.com"}
	for _, kind := range []string{ECDSA256, ECDSA384, RSA2048, RSA3072} {
		r, err := NewRequest(kind, names, who)
		if err != nil {
			t.Fatal(err)
		}
		signed := ca.sign(t, r.CSR)
		pair, err := r.Complete(append(slices.Clone(ca.pem), signed...)) // the wrong way round
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if !slices.Equal(pair.Leaf.DNSNames, names) || strings.Count(string(pair.Chain), "BEGIN") != 1 {
			t.Errorf("%s: names %v, chain %s", kind, pair.Leaf.DNSNames, pair.Chain)
		}
		again, sameNames, sameWho, err := Again(pair.Chain)
		if err != nil || again != kind || sameWho != who || !slices.Equal(sameNames, names) {
			t.Errorf("a renewal would ask for %s %v %+v: %v", again, sameNames, sameWho, err)
		}
		if other, _ := NewRequest(kind, names, who); other != nil {
			if _, err := other.Complete(signed); err == nil {
				t.Errorf("%s: a certificate for another key was accepted", kind)
			}
		}
	}
}

func TestChainIsPutInOrder(t *testing.T) {
	root := newAuthority(t)
	upper, stranger := root.below(t, "Upper"), root.below(t, "Stranger")
	lower := upper.below(t, "Lower")
	r, err := NewRequest(ECDSA256, []string{"a.test"}, Subject{})
	if err != nil {
		t.Fatal(err)
	}
	signed := lower.sign(t, r.CSR)
	pair, err := r.Complete(slices.Concat(root.pem, stranger.pem, upper.pem, lower.pem, signed, signed))
	if want := slices.Concat(signed, lower.pem, upper.pem); err != nil || string(pair.Chain) != string(want) {
		t.Errorf("%v: %s", err, pair.Chain)
	}
}

func TestRequestNeedsUsableDetails(t *testing.T) {
	for what, r := range map[string]struct {
		kind  string
		names []string
		who   Subject
	}{
		"no names": {ECDSA256, nil, Subject{}}, "unknown key": {"dsa", []string{"a.test"}, Subject{}},
		"country": {ECDSA256, []string{"a.test"}, Subject{Country: "Dubai"}}, "long": {ECDSA256, []string{"a.test"}, Subject{Unit: strings.Repeat("x", 65)}},
	} {
		if _, err := NewRequest(r.kind, r.names, r.who); err == nil {
			t.Errorf("%s was accepted", what)
		}
	}
}
