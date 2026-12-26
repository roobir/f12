// Package bundle moves an installation, or a copy of it, to another F12. A bundle is one JSON
// document in the standard age format, encrypted with a passphrase, and the only form in which
// secrets ever leave F12.
package bundle

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"filippo.io/age"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
)

// format counts changes that older versions cannot read.
const format = 1

const (
	workFactor = 18       // of scrypt: a second and 256 MiB per attempt
	maxSize    = 64 << 20 // unpacked
)

// ErrUnreadable means the passphrase or the file is wrong; the format does not tell which.
var ErrUnreadable = errors.New("this passphrase does not open the file, or it is not an F12 bundle")

// ErrNewer means that importing would lose something.
var ErrNewer = errors.New("this bundle was made by a newer F12; update this one first")

// Bundle is the content of the file.
type Bundle struct {
	Format       int           `json:"format"`
	Version      string        `json:"version"` // of the F12 that made it
	CreatedAt    int64         `json:"createdAt"`
	Config       *model.Config `json:"config"`
	Certificates []Certificate `json:"certificates"`
	// ClientSecrets are for the sign-in of visitors.
	ClientSecrets []store.ClientSecret `json:"clientSecrets,omitempty"`
	ACME          *acme.Portable       `json:"acme,omitempty"`
	// Authority is F12's own one for sites, with its key. An F12 before 0.1.2 refuses a file with it.
	Authority string `json:"authority,omitempty"`
}

// Certificate comes with its key. Both are empty if it has not been issued yet.
type Certificate struct {
	Names  []string `json:"names"`
	Source string   `json:"source"`
	Chain  string   `json:"chain,omitempty"`
	Key    string   `json:"key,omitempty"`
	// Kind is the kind of key to renew with. The usual one is left out, so that an older F12 can read the file.
	Kind string `json:"kind,omitempty"`
}

// one at a time, because of the memory that the passphrase takes.
var one sync.Mutex

// Seal encrypts the bundle.
func (b *Bundle) Seal(passphrase string) ([]byte, error) {
	b.Format, b.Version, b.CreatedAt = format, release.Current, time.Now().Unix()
	to, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, err
	}
	to.SetWorkFactor(workFactor)
	one.Lock()
	defer one.Unlock()
	var out bytes.Buffer
	w, err := age.Encrypt(&out, to)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(json.NewEncoder(w).Encode(b), w.Close()); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Open decrypts a bundle. It refuses what this version does not know instead of dropping it.
func Open(file []byte, passphrase string) (*Bundle, error) {
	plain, err := decrypt(file, passphrase)
	if err != nil {
		return nil, err
	}
	var head struct{ Format int }
	if err := json.Unmarshal(plain, &head); err != nil || head.Format < 1 {
		return nil, ErrUnreadable
	}
	if head.Format > format {
		return nil, ErrNewer
	}
	var b Bundle
	d := json.NewDecoder(bytes.NewReader(plain))
	d.DisallowUnknownFields()
	if err := d.Decode(&b); err != nil {
		return nil, fmt.Errorf("%w (%w)", ErrNewer, err)
	}
	if b.Config == nil {
		return nil, ErrUnreadable
	}
	return &b, nil
}

func decrypt(file []byte, passphrase string) ([]byte, error) {
	with, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, ErrUnreadable // empty
	}
	with.SetMaxWorkFactor(workFactor) // the file must not choose how much memory it takes
	one.Lock()
	defer one.Unlock()
	r, err := age.Decrypt(bytes.NewReader(file), with)
	if err != nil {
		return nil, ErrUnreadable
	}
	plain, err := io.ReadAll(io.LimitReader(r, maxSize+1))
	if err != nil || len(plain) > maxSize {
		return nil, ErrUnreadable
	}
	return plain, nil
}
