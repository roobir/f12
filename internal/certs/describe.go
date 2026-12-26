package certs

// What people want to know about a certificate. None of it is secret.

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// Detail describes one certificate of a chain.
type Detail struct {
	Names      []string `json:"names"`
	Subject    string   `json:"subject"`
	Issuer     string   `json:"issuer"`
	SelfSigned bool     `json:"selfSigned"`
	NotBefore  int64    `json:"notBefore"`
	NotAfter   int64    `json:"notAfter"`
	Serial     string   `json:"serial"`
	Key        string   `json:"key"` // such as RSA 2048
	SHA256     string   `json:"sha256"`
	PEM        string   `json:"pem"`
}

// Describe reads a chain, leaf first as it is stored. Anything but certificates is ignored, so a key
// that someone pasted along never comes back.
func Describe(chain []byte) ([]Detail, error) {
	out := []Detail{}
	for block, rest := pem.Decode(chain); block != nil; block, rest = pem.Decode(rest) {
		if block.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("one of the certificates cannot be read: %w", err)
		}
		out = append(out, describe(c))
	}
	if len(out) == 0 {
		return nil, errors.New("no certificate found; the text must start with -----BEGIN CERTIFICATE-----")
	}
	return out, nil
}

func describe(c *x509.Certificate) Detail {
	return Detail{Names: Names(c), Subject: title(c.Subject), Issuer: title(c.Issuer),
		SelfSigned: bytes.Equal(c.RawSubject, c.RawIssuer) && c.CheckSignature(c.SignatureAlgorithm, c.RawTBSCertificate, c.Signature) == nil,
		NotBefore:  c.NotBefore.Unix(), NotAfter: c.NotAfter.Unix(), Serial: pairs(c.SerialNumber.Bytes()), Key: keyName(c.PublicKey),
		SHA256: Fingerprint(c.Raw), PEM: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw}))}
}

// title is the name that people know, with the organization if it adds something.
func title(n pkix.Name) string {
	org := strings.Join(n.Organization, ", ")
	switch {
	case n.CommonName == "" && org == "":
		return n.String()
	case n.CommonName == "":
		return org
	case org == "" || strings.Contains(n.CommonName, org):
		return n.CommonName
	}
	return n.CommonName + " (" + org + ")"
}

func keyName(key any) string {
	switch k := key.(type) {
	case *rsa.PublicKey:
		return fmt.Sprintf("RSA %d", k.N.BitLen())
	case *ecdsa.PublicKey:
		return "ECDSA " + k.Curve.Params().Name
	case ed25519.PublicKey:
		return "Ed25519"
	}
	return "Unknown"
}

// Fingerprint is the SHA-256 of a certificate in DER, written as browsers show it.
func Fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return pairs(sum[:])
}

func pairs(b []byte) string {
	out := make([]string, len(b))
	for i := range b {
		out[i] = strings.ToUpper(hex.EncodeToString(b[i : i+1]))
	}
	return strings.Join(out, ":")
}
