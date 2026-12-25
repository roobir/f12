package control

import (
	"context"
	"crypto/tls"
	"errors"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

const fallbackCert, fallbackKey = "fallback-cert", "fallback-key"

// certificates returns every usable certificate.
func (c *Controller) certificates(ctx context.Context) ([]compile.Certificate, error) {
	rows, err := c.store.Certificates(ctx)
	if err != nil {
		return nil, err
	}
	out := []compile.Certificate{}
	for _, r := range rows {
		if r.Chain == "" {
			continue
		}
		key, err := c.store.Secret(ctx, store.KeySecret(r.ID))
		if err != nil {
			return nil, err
		}
		out = append(out, compile.Certificate{ID: r.ID, Names: r.Names, Chain: []byte(r.Chain), Key: key})
	}
	return out, nil
}

// fallback is self-signed for a name that nobody uses. It keeps the HTTPS port open, so that TLS
// passthrough and the first site work before a certificate is issued.
func (c *Controller) fallback(ctx context.Context) ([]compile.Certificate, error) {
	chain, err := c.store.Secret(ctx, fallbackCert)
	if errors.Is(err, store.ErrNotFound) {
		pair, err := certs.SelfSigned("f12.invalid")
		if err != nil {
			return nil, err
		}
		if err := errors.Join(c.store.SetSecret(ctx, fallbackKey, pair.Key), c.store.SetSecret(ctx, fallbackCert, pair.Chain)); err != nil {
			return nil, err
		}
		chain = pair.Chain
	} else if err != nil {
		return nil, err
	}
	key, err := c.store.Secret(ctx, fallbackKey)
	return []compile.Certificate{{ID: "fallback", Chain: chain, Key: key}}, err
}

// needed picks the certificates that hosts of a group need, which is at least one.
func (c *Controller) needed(ctx context.Context, cfg *model.Config, group string, all []compile.Certificate) ([]compile.Certificate, error) {
	out := slices.DeleteFunc(slices.Clone(all), func(x compile.Certificate) bool { return !cfg.NeedsCertificate(group, x.Names) })
	if len(out) == 0 {
		return c.fallback(ctx)
	}
	return out, nil
}

// AdminCertificate picks the certificate for the administration page: a real one if it covers the
// name the browser asked for, otherwise the first one, which may be self-signed.
func (c *Controller) AdminCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	list, err := c.certificates(hello.Context())
	if err == nil && len(list) == 0 {
		list, err = c.fallback(hello.Context())
	}
	if err != nil {
		return nil, err
	}
	chosen := list[0]
	name := strings.ToLower(hello.ServerName)
	for _, x := range list {
		if name != "" && slices.ContainsFunc(x.Names, func(san string) bool { return model.CertCovers(san, name) }) {
			chosen = x
			break
		}
	}
	pair, err := tls.X509KeyPair(chosen.Chain, chosen.Key)
	return &pair, err
}
