package bundle

// Between a bundle and the database.

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// Collect gathers the draft, the certificates and the DNS account. Users, hosts and history stay.
func Collect(ctx context.Context, st *store.Store, m *acme.Manager) (*Bundle, error) {
	config, err := st.Draft(ctx)
	if err != nil {
		return nil, err
	}
	b := &Bundle{Config: config, Certificates: []Certificate{}}
	rows, err := st.Certificates(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		c := Certificate{Names: r.Names, Source: r.Source, Chain: r.Chain}
		if r.KeyKind != certs.ECDSA256 {
			c.Kind = r.KeyKind
		}
		if r.Chain != "" {
			key, err := st.Secret(ctx, store.KeySecret(r.ID))
			if err != nil {
				return nil, err
			}
			c.Key = string(key)
		}
		b.Certificates = append(b.Certificates, c)
	}
	if b.ClientSecrets, err = clientSecrets(ctx, st, config); err != nil {
		return nil, err
	}
	b.ACME, err = m.Export(ctx)
	return b, err
}

// Options say how to import.
type Options struct {
	// Merge adds to the draft. Otherwise the bundle replaces it.
	Merge bool
	// Lab makes a copy that leaves the original's servers and certificates alone: every pool
	// member is offline, and nothing is ordered or renewed.
	Lab bool
}

// Import loads the bundle into the draft, which someone still has to publish. Certificates and the
// DNS account have no draft, so what is already here always stays. The notes say what was left out.
func (b *Bundle) Import(ctx context.Context, st *store.Store, m *acme.Manager, o Options) (notes []string, err error) {
	if o.Lab {
		isolate(b.Config)
	}
	have, err := st.Certificates(ctx)
	if err != nil {
		return nil, err
	}
	add := []store.CertificateWithKey{}
	for _, c := range b.Certificates {
		x, problem := c.convert(have, o.Lab)
		if problem != "" {
			notes = append(notes, fmt.Sprintf("The certificate for %s was left out: %s.", strings.Join(c.Names, ", "), problem))
			continue
		}
		add, have = append(add, x), append(have, x.Certificate)
	}
	account, note, err := b.account(ctx, m, o.Lab)
	if err != nil {
		return nil, err
	}
	if note != "" {
		notes = append(notes, note)
	}
	if !o.Merge && b.Config.Settings.CrowdSec.On() {
		notes = append(notes, "The key for CrowdSec was left out. Every F12 needs its own, because CrowdSec remembers by key what it has told.")
	}
	secrets, err := b.newSecrets(ctx, st)
	if err != nil {
		return nil, err
	}
	if err := st.Import(ctx, b.Config, o.Merge, add, secrets); err != nil {
		return nil, err
	}
	if account != nil {
		return notes, m.Import(ctx, account)
	}
	return notes, nil
}

func isolate(c *model.Config) {
	for _, p := range c.Pools {
		for i := range p.Members {
			p.Members[i].State = model.MemberOffline
		}
	}
}

// convert returns the certificate as a new one for this installation, or the reason to leave it out.
func (c Certificate) convert(have []store.Certificate, lab bool) (x store.CertificateWithKey, problem string) {
	if len(c.Names) == 0 || slices.ContainsFunc(c.Names, func(n string) bool { return !model.ValidHost(n) }) {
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
	if !renewable {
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
