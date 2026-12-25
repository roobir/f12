package certs

// Certificates that someone else signs: a key and a request (CSR) from here, and the answer of the authority.

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"strings"
	"unicode/utf8"
)

// Kinds of keys that F12 makes. They are the ones that public authorities accept.
const (
	ECDSA256 = "ecdsa-p256"
	ECDSA384 = "ecdsa-p384"
	RSA2048  = "rsa-2048"
	RSA3072  = "rsa-3072"
	RSA4096  = "rsa-4096"
)

// Kinds lists them, the usual choice first.
var Kinds = []string{ECDSA256, ECDSA384, RSA2048, RSA3072, RSA4096}

// Subject says who asks. Everything is optional; many authorities replace it anyway.
type Subject struct {
	Organization string `json:"organization,omitempty"`
	Unit         string `json:"unit,omitempty"`
	Locality     string `json:"locality,omitempty"`
	State        string `json:"state,omitempty"`
	Country      string `json:"country,omitempty"` // two letters
}

// Request is what waits for an authority. It holds the private key.
type Request struct {
	Kind    string   `json:"kind"`
	Names   []string `json:"names"`
	Subject Subject  `json:"subject"`
	CSR     string   `json:"csr"` // PEM
	Key     []byte   `json:"key"` // PEM
}

// NewRequest makes a new key and has it sign the request.
func NewRequest(kind string, names []string, s Subject) (*Request, error) {
	name, err := s.name()
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, errors.New("enter at least one name")
	}
	if len(names[0]) <= 64 { // a longer one is not allowed here, and browsers only read the list of names
		name.CommonName = names[0]
	}
	key, err := newKey(kind)
	if err != nil {
		return nil, err
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: name, DNSNames: names}, key)
	if err != nil {
		return nil, err
	}
	rawKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	return &Request{Kind: kind, Names: names, Subject: s,
		CSR: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der})),
		Key: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rawKey})}, nil
}

func newKey(kind string) (crypto.Signer, error) {
	bits := map[string]int{RSA2048: 2048, RSA3072: 3072, RSA4096: 4096}[kind]
	switch {
	case kind == ECDSA256:
		return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case kind == ECDSA384:
		return ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case bits > 0:
		return rsa.GenerateKey(rand.Reader, bits)
	}
	return nil, errors.New("choose a kind of key")
}

func (s Subject) name() (pkix.Name, error) {
	list := func(v string) []string {
		if v = strings.TrimSpace(v); v == "" {
			return nil
		}
		return []string{v}
	}
	for _, v := range []string{s.Organization, s.Unit, s.Locality, s.State} {
		if utf8.RuneCountInString(v) > 64 || strings.ContainsAny(v, "\r\n\x00") {
			return pkix.Name{}, errors.New("each detail of the organization can have at most 64 characters")
		}
	}
	if len(s.Country) != 0 && (len(s.Country) != 2 || strings.Trim(s.Country, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "") {
		return pkix.Name{}, errors.New("the country must have two capital letters, such as AE")
	}
	return pkix.Name{Organization: list(s.Organization), OrganizationalUnit: list(s.Unit), Locality: list(s.Locality),
		Province: list(s.State), Country: list(s.Country)}, nil
}

// Again returns what a request for a renewal needs, read from the certificate in use.
func Again(chain []byte) (kind string, names []string, s Subject, err error) {
	leaf, err := Leaf(chain)
	if err != nil {
		return "", nil, s, err
	}
	first := func(v []string) string { return strings.Join(v[:min(len(v), 1)], "") }
	n := leaf.Subject
	s = Subject{first(n.Organization), first(n.OrganizationalUnit), first(n.Locality), first(n.Province), first(n.Country)}
	return kindOf(leaf.PublicKey), leaf.DNSNames, s, nil
}

// kindOf names the kind of a key, or the nearest one that F12 makes.
func kindOf(key any) string {
	switch k := key.(type) {
	case *rsa.PublicKey:
		if kind := map[int]string{3072: RSA3072, 4096: RSA4096}[k.N.BitLen()]; kind != "" {
			return kind
		}
		return RSA2048
	case *ecdsa.PublicKey:
		if k.Curve.Params().BitSize > 256 {
			return ECDSA384
		}
	}
	return ECDSA256
}
