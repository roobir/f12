package certs

// Certificates that F12 signs itself: with their own key, or with the key of an authority.

import (
	"crypto"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"time"
)

const (
	// MaxDays is the longest that a self-signed certificate may last.
	MaxDays = 3650
	// clockSlack lets a new certificate work on devices whose clock is a little behind.
	clockSlack = time.Hour
	fallback   = MaxDays * 24 * time.Hour
)

// Signer is an authority: its certificate and its key.
type Signer struct {
	Cert *x509.Certificate
	Key  crypto.Signer
}

// SelfSigned makes a ten-year certificate for the names.
func SelfSigned(names ...string) (*Pair, error) { return Issue(ECDSA256, names, fallback, nil) }

// Issue makes a new key and a certificate for it. Without a signer, the certificate signs itself.
func Issue(kind string, names []string, lasts time.Duration, by *Signer) (*Pair, error) {
	if len(names) == 0 || lasts <= 0 {
		return nil, errors.New("a certificate needs a name and some time to be valid")
	}
	key, err := newKey(kind)
	if err != nil {
		return nil, err
	}
	serial, err := Serial()
	if err != nil {
		return nil, err
	}
	hosts, ips := split(names)
	t := &x509.Certificate{SerialNumber: serial, Subject: subjectFor(names), DNSNames: hosts, IPAddresses: ips,
		NotBefore: time.Now().Add(-clockSlack), NotAfter: time.Now().Add(lasts),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	if by == nil {
		by = &Signer{t, key}
	} else if t.NotAfter.After(by.Cert.NotAfter) {
		t.NotAfter = by.Cert.NotAfter
	}
	der, err := x509.CreateCertificate(rand.Reader, t, by.Cert, key.Public(), by.Key)
	if err != nil {
		return nil, err
	}
	rawKey, err := EncodeKey(key)
	if err != nil {
		return nil, err
	}
	return Parse(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), rawKey)
}

// Serial returns a random serial number.
func Serial() (*big.Int, error) { return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127)) }

// EncodeKey returns a private key as PEM.
func EncodeKey(key crypto.Signer) ([]byte, error) {
	raw, err := x509.MarshalPKCS8PrivateKey(key)
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}), err
}
