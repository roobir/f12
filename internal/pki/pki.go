// Package pki is F12's own certificate authority. It only identifies F12 hosts to each other;
// websites never see it. Every installation creates its own on first start.
package pki

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"time"
)

const (
	// ControlName is the name every control host proves to have. Hosts check it instead of an
	// address, so the control host can move, and no other host can pretend to be it.
	ControlName = "control.f12.internal"

	rootYears = 10
	// Lifetime of a host's certificate, and the age at which it is renewed.
	Lifetime   = 30 * 24 * time.Hour
	RenewAfter = 10 * 24 * time.Hour
	// clockSlack lets a new certificate work on a host whose clock is a little behind.
	clockSlack = time.Hour
)

// Root is the certificate authority with its private key.
type Root struct {
	Cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

// NewRoot creates a certificate authority.
func NewRoot() (*Root, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	t := &x509.Certificate{Subject: pkix.Name{CommonName: "F12 internal authority"},
		NotBefore: time.Now().Add(-clockSlack), NotAfter: time.Now().AddDate(rootYears, 0, 0),
		KeyUsage: x509.KeyUsageCertSign, IsCA: true, MaxPathLenZero: true}
	cert, err := sign(t, t, &key.PublicKey, key)
	return &Root{cert, key}, err
}

// Encode returns the certificate and key as one PEM text.
func (r *Root) Encode() ([]byte, error) {
	key, err := EncodeKey(r.key)
	return append(EncodeCert(r.Cert), key...), err
}

// ParseRoot is the reverse of Encode.
func ParseRoot(text []byte) (*Root, error) {
	pair, err := tls.X509KeyPair(text, text)
	if err != nil {
		return nil, err
	}
	k, ok := pair.PrivateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("the internal authority has an unexpected kind of key")
	}
	return &Root{pair.Leaf, k}, nil
}

// Pool returns the authority as the only trusted one.
func (r *Root) Pool() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(r.Cert)
	return pool
}

// Control creates the certificate of a control host. The authority is part of the chain, because
// a joining host only knows its fingerprint.
func (r *Root) Control() (*tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	leaf, err := r.issue(pkix.Name{CommonName: ControlName}, &key.PublicKey, x509.ExtKeyUsageServerAuth, ControlName)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{Certificate: [][]byte{leaf.Raw, r.Cert.Raw}, PrivateKey: key, Leaf: leaf}, nil
}

// Host signs a host's request. Only the public key is taken from the request: the host does not
// get to say who it is or what the certificate is good for.
func (r *Root) Host(id string, request []byte) (*x509.Certificate, error) {
	csr, err := x509.ParseCertificateRequest(request)
	if err != nil {
		return nil, err
	}
	if err := csr.CheckSignature(); err != nil {
		return nil, err
	}
	if k, ok := csr.PublicKey.(*ecdsa.PublicKey); !ok || k.Curve != elliptic.P256() {
		return nil, errors.New("the host must use a P-256 key")
	}
	return r.issue(pkix.Name{CommonName: id}, csr.PublicKey, x509.ExtKeyUsageClientAuth)
}

func (r *Root) issue(who pkix.Name, public any, usage x509.ExtKeyUsage, names ...string) (*x509.Certificate, error) {
	return sign(&x509.Certificate{Subject: who, DNSNames: names, NotBefore: time.Now().Add(-clockSlack), NotAfter: time.Now().Add(Lifetime),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}}, r.Cert, public, r.key)
}

func sign(t, parent *x509.Certificate, public any, key *ecdsa.PrivateKey) (*x509.Certificate, error) {
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return nil, err
	}
	t.SerialNumber, t.BasicConstraintsValid = serial, true
	der, err := x509.CreateCertificate(rand.Reader, t, parent, public, key)
	if err != nil {
		return nil, err
	}
	return x509.ParseCertificate(der)
}

// Fingerprint identifies an authority inside a join code.
func Fingerprint(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return hex.EncodeToString(sum[:])
}

// EncodeCert returns a certificate as PEM.
func EncodeCert(c *x509.Certificate) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw})
}

// EncodeKey returns a private key as PEM.
func EncodeKey(k *ecdsa.PrivateKey) ([]byte, error) {
	raw, err := x509.MarshalPKCS8PrivateKey(k)
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}), err
}
