package patch

// Virtual patches from outside: one file with a signature in front of the catalogue. They reach installations without
// an update of F12, because a patch is worth most in the first days of a flaw.

import (
	"bytes"
	"crypto/ed25519"
	_ "embed" // for the licence
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/roobir/f12/internal/release"
)

const purpose = "f12 virtual patches v1\n" // what the signature is for

//go:embed LICENSE-CrowdSec-Hub
var hubLicence string

// Notice says where the patches come from, and under which licence.
var Notice = "These virtual patches are F12's own form of rules from the CrowdSec Hub, https://github.com/crowdsecurity/hub. " +
	"The source of each patch names the rule. Their licence:\n\n" + hubLicence

// MaxFile limits a file with patches; 240 of them need 200 KB.
const MaxFile = 4 << 20

// Offer says for whom a catalogue from outside is.
type Offer struct {
	Released time.Time `json:"released"`
	Expires  time.Time `json:"expires"` // stops replay of an old list; what is installed keeps working
	// MinF12 is the oldest F12 that understands every patch in it; empty means any.
	MinF12    string `json:"minF12,omitempty"`
	Changelog string `json:"changelog,omitempty"`
}

type file struct {
	// Notice goes with every copy, as the licence of the CrowdSec Hub asks. Older versions of F12 ignore it.
	Notice string `json:"notice,omitempty"`
	Offer
	Catalogue
}

// Sign makes a file for publishing. It refuses what F12 would refuse.
func Sign(c *Catalogue, o Offer, key ed25519.PrivateKey) ([]byte, error) {
	if err := c.check(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(file{Notice, o, *c})
	if err != nil {
		return nil, err
	}
	return append([]byte(release.SignFor(purpose, raw, key)+"\n"), raw...), nil
}

// Open checks the signature of a file and then reads it. It does not look at the dates: see Usable.
func Open(raw []byte, keys []ed25519.PublicKey) (*Catalogue, *Offer, error) {
	signature, body, found := bytes.Cut(raw, []byte("\n"))
	if !found || len(raw) > MaxFile {
		return nil, nil, errors.New("this is not a file with virtual patches")
	}
	if err := release.CheckSignature(purpose, body, string(signature), keys); err != nil {
		return nil, nil, fmt.Errorf("these virtual patches cannot be trusted: %w", err)
	}
	var f file
	if err := json.Unmarshal(body, &f); err != nil {
		return nil, nil, fmt.Errorf("read the virtual patches: %w", err)
	}
	return &f.Catalogue, &f.Offer, f.check()
}

// Usable reports why patches from outside may not be installed now.
func (o Offer) Usable(running release.Version, now time.Time) error {
	if now.After(o.Expires) {
		return fmt.Errorf("these virtual patches expired on %s; get newer ones, and check this server's clock (%s)", o.Expires.Format(time.DateOnly), now.Format(time.DateOnly))
	}
	if o.MinF12 == "" {
		return nil
	}
	needed, err := release.ParseVersion(o.MinF12)
	if err != nil {
		return err
	}
	if running.Compare(needed) < 0 {
		return fmt.Errorf("these virtual patches need F12 %s or newer; update F12 first", needed)
	}
	return nil
}

// Newer reports whether c is a later version than other.
func (c *Catalogue) Newer(other *Catalogue) bool {
	a, err1 := release.ParseVersion(c.Version)
	b, err2 := release.ParseVersion(other.Version)
	return err1 == nil && err2 == nil && a.Compare(b) > 0
}
