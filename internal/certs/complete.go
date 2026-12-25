package certs

// The answer of an authority to a request.

import (
	"bytes"
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"slices"
)

// Complete joins the answer of the authority with the key of the request. Authorities send their
// certificates in any order; the one for this key has to come first.
func (r *Request) Complete(answer []byte) (*Pair, error) {
	block, _ := pem.Decode(r.Key)
	if block == nil {
		return nil, errors.New("the key of this request cannot be read")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	own, ok := key.(crypto.Signer).Public().(interface{ Equal(x crypto.PublicKey) bool })
	if !ok {
		return nil, errors.New("the key of this request has an unexpected type")
	}
	var leaf *x509.Certificate
	var others []*x509.Certificate
	for block, rest := pem.Decode(answer); block != nil; block, rest = pem.Decode(rest) {
		if block.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("one of the certificates cannot be read: %w", err)
		}
		if !own.Equal(c.PublicKey) {
			others = append(others, c)
		} else if leaf == nil {
			leaf = c
		}
	}
	if leaf == nil {
		return nil, errors.New("no certificate in this text belongs to the request; it must start with -----BEGIN CERTIFICATE----- and be the answer to exactly this request")
	}
	return Parse(inOrder(leaf, others), r.Key)
}

// inOrder puts each certificate before the one that signed it, as some visitors insist on. The root is
// left out, because they have it already, and so is what does not belong to the chain.
func inOrder(leaf *x509.Certificate, others []*x509.Certificate) (chain []byte) {
	for c := leaf; c != nil; {
		chain = append(chain, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw})...)
		i := slices.IndexFunc(others, func(o *x509.Certificate) bool {
			sameKey := len(c.AuthorityKeyId) == 0 || len(o.SubjectKeyId) == 0 || bytes.Equal(c.AuthorityKeyId, o.SubjectKeyId)
			return !bytes.Equal(o.RawIssuer, o.RawSubject) && bytes.Equal(c.RawIssuer, o.RawSubject) && sameKey
		})
		if i < 0 {
			break
		}
		c = others[i] // on its own line, as Delete moves the rest
		others = slices.Delete(others, i, i+1)
	}
	return chain
}
