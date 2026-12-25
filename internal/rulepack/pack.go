// Package rulepack is the format in which firewall rules reach F12: one file with the rules and a
// signed manifest. It checks such a file, and puts the rules on the disk of a host.
package rulepack

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/release"
)

// Product is the only product these manifests may describe.
const Product = "f12-rules"

const purpose = "f12 rule pack v1\n" // what the signature is for

// Manifest describes a pack. Its signature covers the exact bytes of the JSON file.
type Manifest struct {
	Product  string    `json:"product"`
	Version  string    `json:"version"` // of the OWASP Core Rule Set
	Released time.Time `json:"released"`
	Expires  time.Time `json:"expires"` // stops replay of an old pack; what is installed keeps working
	// MinF12 is the oldest F12 whose settings suit these rules; empty means any.
	MinF12 string `json:"minF12,omitempty"`
	// Urgent asks administrators not to wait for the end of the trial.
	Urgent    bool              `json:"urgent,omitempty"`
	Files     map[string]string `json:"files"` // SHA-256 by name
	Changelog string            `json:"changelog"`
}

// Ref names a pack by version and content.
type Ref struct {
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// Pack is a complete pack in memory. Its files match the manifest.
type Pack struct {
	Manifest  Manifest
	files     map[string][]byte
	raw       []byte // the manifest as it was signed
	signature string // empty for rules that came with the image
}

// Ref returns version and digest. Two packs with the same rules have the same digest, no matter who
// signed them and when.
func (p *Pack) Ref() Ref { return Ref{p.Manifest.Version, digest(p.Manifest.Files)} }

func digest(files map[string]string) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		h.Write([]byte(files[name] + " " + name + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func sum(body []byte) string {
	s := sha256.Sum256(body)
	return hex.EncodeToString(s[:])
}

// Verify decides whether a pack from outside may be used. running is this version of F12.
func (p *Pack) Verify(keys []ed25519.PublicKey, running release.Version, now time.Time) error {
	if err := release.CheckSignature(purpose, p.raw, p.signature, keys); err != nil {
		return fmt.Errorf("these rules cannot be trusted: %w", err)
	}
	if now.After(p.Manifest.Expires) {
		return fmt.Errorf("the offer of rules %s expired on %s; get a newer one, and check this server's clock (%s)",
			p.Manifest.Version, p.Manifest.Expires.Format(time.DateOnly), now.Format(time.DateOnly))
	}
	if p.Manifest.MinF12 == "" {
		return nil
	}
	needed, err := release.ParseVersion(p.Manifest.MinF12)
	if err != nil {
		return err
	}
	if running.Compare(needed) < 0 {
		return fmt.Errorf("rules %s need F12 %s or newer; update F12 first", p.Manifest.Version, needed)
	}
	return nil
}

// Sign makes a pack from outside ready to be published.
func (p *Pack) Sign(key ed25519.PrivateKey) { p.signature = release.SignFor(purpose, p.raw, key) }

// FromDir reads the rules in a directory as the Core Rule Set ships them, with a file VERSION beside
// them. The result is not signed: it is for rules in the container image, which is trusted.
func FromDir(dir string, m Manifest) (*Pack, error) {
	if m.Version == "" {
		text, err := os.ReadFile(filepath.Join(dir, "VERSION"))
		if err != nil {
			return nil, err
		}
		m.Version = strings.TrimSpace(string(text))
	}
	files, err := readRules(filepath.Join(dir, rulesDir))
	if err != nil {
		return nil, err
	}
	m.Product, m.Files = Product, map[string]string{}
	for name, body := range files {
		m.Files[name] = sum(body)
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	p := &Pack{Manifest: m, files: files, raw: raw}
	return p, p.check()
}

// check makes sure that the files are the ones in the manifest, and nothing else.
func (p *Pack) check() error {
	if p.Manifest.Product != Product {
		return fmt.Errorf("the manifest is for %q, not for firewall rules", p.Manifest.Product)
	}
	if _, err := release.ParseVersion(p.Manifest.Version); err != nil {
		return err
	}
	if len(configs(p.Manifest.Files)) == 0 {
		return errors.New("there are no firewall rules in it")
	}
	for name, want := range p.Manifest.Files {
		if body, ok := p.files[name]; !ok || sum(body) != want {
			return fmt.Errorf("%s is missing or damaged", name)
		}
	}
	for name := range p.files {
		if _, listed := p.Manifest.Files[name]; !listed {
			return fmt.Errorf("%s is not in the manifest", name)
		}
	}
	return nil
}
