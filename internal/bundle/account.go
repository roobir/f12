package bundle

// The DNS account for ordering certificates.

import (
	"context"
	"fmt"

	"github.com/roobir/f12/internal/acme"
)

// account returns the DNS account to import, if any.
func (b *Bundle) account(ctx context.Context, m *acme.Manager, lab bool) (*acme.Portable, string, error) {
	if b.ACME == nil {
		return nil, "", nil
	}
	if lab {
		return nil, "The DNS account was left out, so this copy does not order or renew certificates.", nil
	}
	here, err := m.Export(ctx)
	if err != nil {
		return nil, "", err
	}
	if here != nil {
		return nil, "The DNS account was left out, as there already is one here.", nil
	}
	if err := b.ACME.Account.Check(); err != nil {
		return nil, fmt.Sprintf("The DNS account was left out: %s.", err), nil
	}
	return b.ACME, "", nil
}
