// Package release defines what an F12 update is: a signed manifest, the binaries it vouches for
// and the rules that decide whether an installation may take it.
package release

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Asset names in a release and in /data/bin.
const (
	ManifestName  = "manifest.json"
	SignatureName = "manifest.sig"
)

// Manifest describes one release. Its signature covers the exact bytes of the JSON file.
type Manifest struct {
	Product  string    `json:"product"` // always "f12"; a key must not vouch for other things
	Version  string    `json:"version"` // without a leading v
	Released time.Time `json:"released"`
	Expires  time.Time `json:"expires"` // stops replay of an old release to a server that cannot reach us
	// Engine is the image generation (Envoy, Coraza and the .so) this binary was built for.
	Engine    string              `json:"engine"`
	Schema    int                 `json:"schema"`
	Artifacts map[string]Artifact `json:"artifacts"` // by "linux/amd64"
	Changelog string              `json:"changelog"`
}

// Artifact is one downloadable binary.
type Artifact struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Product is the only product these manifests may describe.
const Product = "f12"

// signingContext separates these signatures from any other use of the same key.
const signingContext = "f12 release manifest v1\n"

// PackagesContext does the same for the checksums of packages, which deploy/lxc/f12-lxc.sh checks.
const PackagesContext = "f12 packages v1\n"

// Sign returns the detached signature of a manifest file.
func Sign(raw []byte, key ed25519.PrivateKey) string { return SignFor(signingContext, raw, key) }

// SignFor signs raw for one purpose. A signature for one purpose is worthless for any other.
func SignFor(purpose string, raw []byte, key ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(key, append([]byte(purpose), raw...)))
}

// CheckSignature accepts a signature by any of the trusted keys.
func CheckSignature(purpose string, raw []byte, signature string, keys []ed25519.PublicKey) error {
	if len(keys) == 0 {
		return errors.New("this build trusts no release key, so it cannot verify updates")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return errors.New("the signature is malformed")
	}
	message := append([]byte(purpose), raw...)
	for _, k := range keys {
		if ed25519.Verify(k, message, sig) {
			return nil
		}
	}
	return errors.New("it is not signed by a trusted key")
}

// Verify checks the signature against every trusted key and only then parses the manifest.
func Verify(raw []byte, signature string, keys []ed25519.PublicKey) (*Manifest, error) {
	if err := CheckSignature(signingContext, raw, signature, keys); err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("read release manifest: %w", err)
	}
	if m.Product != Product {
		return nil, fmt.Errorf("the manifest is for %q, not for F12", m.Product)
	}
	if _, err := ParseVersion(m.Version); err != nil {
		return nil, err
	}
	return &m, nil
}

// ParseKeys reads comma-separated base64 public keys.
func ParseKeys(text string) ([]ed25519.PublicKey, error) {
	var keys []ed25519.PublicKey
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(part)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("release key %q is not a base64 Ed25519 public key", part)
		}
		keys = append(keys, raw)
	}
	return keys, nil
}
