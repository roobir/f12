// Package authority is F12's own small certificate authority for sites at home or in a company, where
// no public authority helps. People trust it once on their devices. It has nothing to do with package
// pki, by which F12 hosts know each other: another key, stored apart, that never signs for hosts.
package authority

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/certs"
)

const (
	rootYears  = 10
	clockSlack = time.Hour
	maxName    = 50 // it is shown on every device, with a prefix, and 64 characters are the limit
)

// Refused says why the authority does not do something, in words for the person who asked.
type Refused string

func (r Refused) Error() string { return string(r) }

// Root is the authority with its key.
type Root struct {
	Cert *x509.Certificate
	key  crypto.Signer
	text []byte // PEM of both
}

// New makes an authority that can only vouch for the domains. The limit is part of its certificate,
// so browsers enforce it even against someone who stole the key.
func New(name string, domains []string) (*Root, error) {
	within, err := parseLimits(domains)
	if err != nil {
		return nil, err
	}
	if name = strings.TrimSpace(name); name == "" {
		name = domains[0]
	}
	if len(name) > maxName || strings.ContainsFunc(name, func(r rune) bool { return r < ' ' || r > '~' }) {
		return nil, Refused("the name can have up to 50 letters, digits, spaces and signs from the English keyboard")
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := certs.Serial()
	if err != nil {
		return nil, err
	}
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "F12 sites: " + name},
		NotBefore: time.Now().Add(-clockSlack), NotAfter: time.Now().AddDate(rootYears, 0, 0),
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA: true, MaxPathLenZero: true, BasicConstraintsValid: true}
	within.into(t)
	der, err := x509.CreateCertificate(rand.Reader, t, t, key.Public(), key)
	if err != nil {
		return nil, err
	}
	rawKey, err := certs.EncodeKey(key)
	if err != nil {
		return nil, err
	}
	return Parse(append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), rawKey...))
}

// Parse reads an authority as Text returns it.
func Parse(text []byte) (*Root, error) {
	pair, err := tls.X509KeyPair(text, text)
	if err != nil {
		return nil, err
	}
	key, ok := pair.PrivateKey.(crypto.Signer)
	if !ok || !pair.Leaf.IsCA || len(limitsOf(pair.Leaf).list()) == 0 {
		return nil, errors.New("this is not an authority of F12")
	}
	return &Root{pair.Leaf, key, text}, nil
}

// Text returns the certificate and the key as one PEM text.
func (r *Root) Text() []byte { return r.text }

// PEM returns the certificate, which is public.
func (r *Root) PEM() string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: r.Cert.Raw}))
}

// Domains lists what it can vouch for.
func (r *Root) Domains() []string { return limitsOf(r.Cert).list() }

// Outside returns the first name that it cannot vouch for, or nothing.
func (r *Root) Outside(names []string) string {
	within := limitsOf(r.Cert)
	if i := slices.IndexFunc(names, func(n string) bool { return !within.allow(n) }); i >= 0 {
		return names[i]
	}
	return ""
}

// Signed reports whether the certificate at the start of a chain comes from this authority.
func (r *Root) Signed(leaf *x509.Certificate) bool { return leaf.CheckSignatureFrom(r.Cert) == nil }

func (r *Root) issue(kind string, names []string) (*certs.Pair, error) {
	if n := r.Outside(names); n != "" {
		return nil, Refused("the authority of F12 is limited to " + strings.Join(r.Domains(), ", ") + ", and " + n + " is outside")
	}
	return certs.Issue(kind, names, leafDays*24*time.Hour, &certs.Signer{Cert: r.Cert, Key: r.key})
}
