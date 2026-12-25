package pki

// Checking the control host while joining, and when certificates are due.

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"time"
)

// ErrOtherControl means the address in a join code leads to a different F12, or to something in
// between that opens encrypted connections.
var ErrOtherControl = errors.New("the control host has another identity than the join code says")

// Joining is the TLS configuration of a host that only knows the authority's fingerprint. The
// connection counts as good if the server's chain ends in exactly that authority.
func Joining(fingerprint string) *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, ServerName: ControlName,
		InsecureSkipVerify: true, //nolint:gosec // VerifyConnection below does the complete check
		VerifyConnection: func(s tls.ConnectionState) error {
			_, err := Authority(s, fingerprint)
			return err
		}}
}

// Authority finds the authority with this fingerprint in the server's chain and checks that it
// really vouches for the server.
func Authority(s tls.ConnectionState, fingerprint string) (*x509.Certificate, error) {
	for _, c := range s.PeerCertificates[1:] {
		if Fingerprint(c) != fingerprint {
			continue
		}
		roots := x509.NewCertPool()
		roots.AddCert(c)
		_, err := s.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: roots, DNSName: ControlName})
		return c, err
	}
	return nil, ErrOtherControl
}

// DueForRenewal reports whether a certificate from this authority is old enough to replace.
func DueForRenewal(c *x509.Certificate) bool {
	return time.Until(c.NotAfter) < Lifetime-RenewAfter
}
