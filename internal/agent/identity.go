package agent

// Who this host is. The private key is created here and never leaves the host.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
)

// IdentityFile is in the data directory, beside the copy of the settings and the firewall rules.
const IdentityFile = "host.json"

type identity struct {
	Address     string `json:"address"` // of the control host
	CodeHash    string `json:"codeHash"`
	Key         []byte `json:"key"`         // PEM
	Certificate []byte `json:"certificate"` // PEM
	Authority   []byte `json:"authority"`   // PEM

	pair  tls.Certificate
	roots *x509.CertPool
}

// load returns nil without an error if this host has not joined yet.
func load(dir string) (*identity, error) {
	raw, err := os.ReadFile(filepath.Join(dir, IdentityFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil //nolint:nilnil // documented above
	} else if err != nil {
		return nil, err
	}
	var id identity
	if err := json.Unmarshal(raw, &id); err != nil {
		return nil, fmt.Errorf("%s is damaged; delete it and join again: %w", IdentityFile, err)
	}
	return &id, id.open()
}

// open parses the stored texts.
func (id *identity) open() (err error) {
	if id.pair, err = tls.X509KeyPair(id.Certificate, id.Key); err != nil {
		return err
	}
	id.roots = x509.NewCertPool()
	if !id.roots.AppendCertsFromPEM(id.Authority) {
		return errors.New("the control host sent no authority")
	}
	return nil
}

func (id *identity) expired() bool { return time.Now().After(id.pair.Leaf.NotAfter) }

func (id *identity) save(dir string) error {
	raw, err := json.Marshal(id)
	if err != nil {
		return err
	}
	return replace(filepath.Join(dir, IdentityFile), raw)
}

// request creates a key and the request to certify it.
func request() (key, csr []byte, err error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	if key, err = pki.EncodeKey(k); err != nil {
		return nil, nil, err
	}
	csr, err = x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{}, k)
	return key, csr, err
}

// next builds the identity that follows from the control host's answer.
func next(address, codeHash string, key []byte, c link.Certificate) (*identity, error) {
	id := &identity{Address: address, CodeHash: codeHash, Key: key, Certificate: c.Certificate, Authority: c.Authority}
	return id, id.open()
}
