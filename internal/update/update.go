// Package update finds, verifies and installs newer F12 binaries. The download server is never
// trusted: only the release signature decides, so a mirror or a plain HTTP server is fine.
package update

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
)

const (
	cacheFor        = time.Hour
	downloadTimeout = 15 * time.Minute
)

// Updater is the control-plane side of self-update; the launcher checks everything again.
type Updater struct {
	feed     *feed.Feed
	binDir   string
	keys     []ed25519.PublicKey
	install  release.Installation
	launcher *launcher.Client

	mu      sync.Mutex // one check or installation at a time
	offer   *Offer
	checked time.Time
}

// New creates an updater. client may be nil, which leaves checking available but not installing.
func New(source *feed.Feed, binDir string, keys []ed25519.PublicKey, install release.Installation, client *launcher.Client) *Updater {
	return &Updater{feed: source, binDir: binDir, keys: keys, install: install, launcher: client}
}

// Offer is the answer to "is there anything newer?".
type Offer struct {
	Running string `json:"running"`
	// Install is a version that can be installed now; empty if there is none.
	Install   string `json:"install,omitempty"`
	Changelog string `json:"changelog,omitempty"`
	// Image is a newer version that needs a new container image.
	Image string `json:"image,omitempty"`

	candidate *candidate
}

type candidate struct {
	manifest       *release.Manifest
	raw, signature []byte
	assets         map[string]string
	artifact       release.Artifact
}

// Check looks for newer versions, at most once per hour.
func (u *Updater) Check(ctx context.Context) (*Offer, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.check(ctx)
}

func (u *Updater) check(ctx context.Context) (*Offer, error) {
	if u.offer != nil && time.Since(u.checked) < cacheFor {
		return u.offer, nil
	}
	list, err := u.list(ctx)
	if err != nil {
		return nil, fmt.Errorf("look for updates: %w", err)
	}
	offer := &Offer{Running: u.install.Running.String()}
	for _, r := range list { // newest first
		if r.version.Compare(u.install.Running) <= 0 {
			break
		}
		if u.install.Compatible(r.version) != nil {
			offer.note(r.version)
			continue
		}
		c, err := u.candidate(ctx, r)
		if errors.Is(err, release.ErrNeedsImage) {
			offer.note(r.version)
			continue
		} else if err != nil {
			return nil, err
		}
		offer.Install, offer.Changelog, offer.candidate = c.manifest.Version, c.manifest.Changelog, c
		break
	}
	u.offer, u.checked = offer, time.Now()
	return offer, nil
}

// note remembers the newest version that only an image can deliver.
func (o *Offer) note(v release.Version) {
	if o.Image == "" {
		o.Image = v.String()
	}
}

func (u *Updater) candidate(ctx context.Context, r published) (*candidate, error) {
	raw, err := u.feed.Document(ctx, r.assets[release.ManifestName])
	if err != nil {
		return nil, fmt.Errorf("download the manifest of F12 %s: %w", r.version, err)
	}
	signature, err := u.feed.Document(ctx, r.assets[release.SignatureName])
	if err != nil {
		return nil, fmt.Errorf("download the signature of F12 %s: %w", r.version, err)
	}
	m, err := release.Verify(raw, string(signature), u.keys)
	if err != nil {
		return nil, fmt.Errorf("F12 %s: %w", r.version, err)
	}
	if m.Version != r.version.String() {
		return nil, fmt.Errorf("the release named %s contains F12 %s", r.version, m.Version)
	}
	artifact, err := u.install.Admit(m, time.Now())
	return &candidate{manifest: m, raw: raw, signature: signature, assets: r.assets, artifact: artifact}, err
}
