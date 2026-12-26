// Package certs creates and checks X.509 certificates.
package certs

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"time"
)

// Pair is a PEM chain (leaf first) and its key.
type Pair struct {
	Chain, Key []byte
	Leaf       *x509.Certificate
}

// Parse checks that a chain and key belong together and are usable now.
func Parse(chain, key []byte) (*Pair, error) {
	kp, err := tls.X509KeyPair(chain, key)
	if err != nil {
		return nil, fmt.Errorf("the certificate and key do not form a pair: %w", err)
	}
	if time.Now().After(kp.Leaf.NotAfter) {
		return nil, fmt.Errorf("the certificate expired on %s", kp.Leaf.NotAfter.Format(time.DateOnly))
	}
	if len(Names(kp.Leaf)) == 0 {
		return nil, errors.New("the certificate has no names: neither hostnames nor IP addresses")
	}
	return &Pair{chain, key, kp.Leaf}, nil
}

// Leaf returns the first certificate of a PEM chain.
func Leaf(chain []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(chain)
	if block == nil {
		return nil, errors.New("no certificate found")
	}
	return x509.ParseCertificate(block.Bytes)
}
