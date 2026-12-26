package bundle

// F12's own authority for sites. It moves with the certificates that it signed, so that devices which
// trust it notice nothing.

import (
	"context"
	"errors"

	"github.com/roobir/f12/internal/authority"
	"github.com/roobir/f12/internal/store"
)

// ownAuthority returns the authority for the bundle, or nothing.
func ownAuthority(ctx context.Context, st *store.Store) (string, error) {
	root, err := authority.Load(ctx, st)
	if errors.Is(err, authority.ErrNone) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return string(root.Text()), nil
}

// takeAuthority stores the authority of the bundle if there is none here. It reports whether
// certificates of the bundle's authority can be renewed here.
func (b *Bundle) takeAuthority(ctx context.Context, st *store.Store, lab bool) (renewable bool, note string, err error) {
	if b.Authority == "" {
		return false, "", nil
	}
	if lab {
		return false, "The own authority was left out, so this copy cannot sign certificates that your devices trust.", nil
	}
	if _, err := authority.Parse([]byte(b.Authority)); err != nil {
		return false, "The own authority was left out: " + err.Error() + ".", nil //nolint:nilerr // the note says it
	}
	here, err := ownAuthority(ctx, st)
	switch {
	case err != nil:
		return false, "", err
	case here == b.Authority:
		return true, "", nil
	case here != "":
		return false, "The own authority was left out, as there already is one here. Its certificates work until they expire.", nil
	}
	return true, "", st.SetSecret(ctx, authority.Secret, []byte(b.Authority))
}
