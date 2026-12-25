package acme

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"

	legoacme "github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/store"
)

// publicResolvers find the servers of a zone, and are asked for aliases. The local resolver is no use:
// split-horizon DNS often answers for the same names with internal addresses.
var publicResolvers = []string{"1.1.1.1:53", "9.9.9.9:53"}

// keyTypes translates the kinds of keys. Certificates from before there was a choice have none.
var keyTypes = map[string]certcrypto.KeyType{"": certcrypto.EC256, certs.ECDSA256: certcrypto.EC256, certs.ECDSA384: certcrypto.EC384,
	certs.RSA2048: certcrypto.RSA2048, certs.RSA3072: certcrypto.RSA3072, certs.RSA4096: certcrypto.RSA4096}

// user is the ACME account as lego wants to see it.
type user struct {
	email string
	key   crypto.Signer
}

func (u user) GetEmail() string                           { return u.email }
func (u user) GetRegistration() *legoacme.ExtendedAccount { return nil } // looked up by key each time
func (u user) GetPrivateKey() crypto.Signer               { return u.key }

// obtain orders one certificate. Registering is idempotent: a known key returns its account.
func (m *Manager) obtain(ctx context.Context, a *Account, names []string, kind string) (*certs.Pair, error) {
	keyType, ok := keyTypes[kind]
	if !ok {
		return nil, fmt.Errorf("this version of F12 cannot make a key of the kind %q", kind)
	}
	key, err := m.accountKey(ctx, a)
	if err != nil {
		return nil, err
	}
	config := lego.NewConfig(user{a.Email, key})
	config.UserAgent = "f12"
	config.CADirURL = a.directory()
	if m.httpClient != nil {
		config.HTTPClient = m.httpClient
	}
	client, err := lego.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("reach the certificate authority: %w", err)
	}
	dns, err := a.provider()
	if err != nil {
		return nil, err
	}
	options := dns01.NewOptions()
	options.RecursiveNameservers = a.Resolvers
	if len(options.RecursiveNameservers) == 0 {
		options.RecursiveNameservers = publicResolvers
	}
	dns01.SetDefaultClient(dns01.NewClient(options)) // process-wide in lego; the manager runs one order at a time
	// The certificate authority asks the servers of the zone itself, so only those must have the record. A public
	// resolver that looked too early keeps answering "does not exist" for up to half an hour.
	challenge := append([]dns01.ChallengeOption{dns01.DisableRecursiveNSsPropagationRequirement()}, m.challengeOptions...)
	if err := client.Challenge.SetDNS01Provider(dns, challenge...); err != nil {
		return nil, err
	}
	if _, err := client.Registration.Register(ctx, registration.RegisterOptions{TermsOfServiceAgreed: true}); err != nil {
		return nil, fmt.Errorf("register with the certificate authority: %w", err)
	}
	got, err := client.Certificate.Obtain(ctx, certificate.ObtainRequest{Domains: names, KeyType: keyType, Bundle: true})
	if err != nil {
		return nil, err
	}
	return certs.Parse(got.Certificate, got.PrivateKey)
}

func (a *Account) directory() string {
	if a.Directory == "" {
		return lego.DirectoryURLLetsEncrypt
	}
	return a.Directory
}

// keyName is the secret that holds the key for this CA and address.
func (a *Account) keyName() string {
	id := sha256.Sum256([]byte(a.directory() + "\n" + a.Email))
	return "acme-key/" + hex.EncodeToString(id[:8])
}

func parseAccountKey(der []byte) (*ecdsa.PrivateKey, error) {
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	ec, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("the ACME account key has an unexpected type")
	}
	return ec, nil
}

// accountKey returns the account's key, creating it on first use.
func (m *Manager) accountKey(ctx context.Context, a *Account) (*ecdsa.PrivateKey, error) {
	der, err := m.store.Secret(ctx, a.keyName())
	if err == nil {
		return parseAccountKey(der)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	if der, err = x509.MarshalPKCS8PrivateKey(key); err != nil {
		return nil, err
	}
	return key, m.store.SetSecret(ctx, a.keyName(), der)
}
