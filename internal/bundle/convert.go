package bundle

// Turning a certificate of the bundle into one of this installation.

import (
	"slices"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// convert returns the certificate as a new one for this installation, or the reason to leave it out.
func (c Certificate) convert(have []store.Certificate, lab, own bool) (x store.CertificateWithKey, problem string) {
	if _, err := certs.CleanNames(c.Names); err != nil {
		return x, "it has no valid names"
	}
	if c.Kind != "" && !slices.Contains(certs.Kinds, c.Kind) {
		return x, "it needs a kind of key that this F12 does not know"
	}
	if slices.ContainsFunc(have, func(h store.Certificate) bool { return coversAll(h.Names, c.Names) }) {
		return x, "one here already covers these names"
	}
	x.Certificate = store.Certificate{ID: uuid.NewString(), Names: c.Names, Source: store.SourceACME, Status: store.CertPending, KeyKind: c.Kind}
	renewable := c.Source == store.SourceACME && !lab
	switch {
	case renewable:
	case c.Source == store.SourceSelf, c.Source == store.SourceOwn && own:
		x.Source = c.Source
	default:
		x.Source = store.SourceImport
	}
	if c.Chain == "" && !renewable {
		return x, "it was not issued yet"
	}
	if c.Chain == "" {
		return x, ""
	}
	pair, err := certs.Parse([]byte(c.Chain), []byte(c.Key))
	if err != nil {
		return x, err.Error()
	}
	x.Status, x.NotAfter, x.Chain, x.Key = store.CertReady, pair.Leaf.NotAfter.Unix(), c.Chain, pair.Key
	return x, ""
}

func coversAll(have, names []string) bool {
	return !slices.ContainsFunc(names, func(n string) bool {
		return !slices.ContainsFunc(have, func(h string) bool { return model.CertCovers(h, n) })
	})
}
