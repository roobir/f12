package bundle

// Between a bundle and the database.

import (
	"context"
	"fmt"
	"strings"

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
	if b.Authority, err = ownAuthority(ctx, st); err != nil {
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
	renewable, note, err := b.takeAuthority(ctx, st, o.Lab)
	if err != nil {
		return nil, err
	}
	notes = appendNote(notes, note)
	add := []store.CertificateWithKey{}
	for _, c := range b.Certificates {
		x, problem := c.convert(have, o.Lab, renewable)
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
	notes = appendNote(notes, note)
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

func appendNote(notes []string, note string) []string {
	if note == "" {
		return notes
	}
	return append(notes, note)
}

func isolate(c *model.Config) {
	for _, p := range c.Pools {
		for i := range p.Members {
			p.Members[i].State = model.MemberOffline
		}
	}
}
