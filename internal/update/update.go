// Package update finds, verifies and installs newer F12 binaries. The download server is never
// trusted: only the release signature decides, so a mirror or a plain HTTP server is fine.
package update

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
)

const (
	downloadTimeout = 15 * time.Minute
	// securityTitle is the heading in the changelog of a version that closes a security problem.
	securityTitle = "### Security"
)

// Updater is the control-plane side of self-update; the launcher checks everything again.
type Updater struct {
	feed     *feed.Feed
	binDir   string
	keys     []ed25519.PublicKey
	install  release.Installation
	launcher *launcher.Client

	mu      sync.Mutex // one check or installation at a time, which can take minutes
	checked time.Time

	offer atomic.Pointer[Offer] // nobody who reads it waits for the update server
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
	// Security says that a newer version closes a security problem, and ImageSecurity that one which needs a new image does.
	Security      bool `json:"security,omitempty"`
	ImageSecurity bool `json:"imageSecurity,omitempty"`
	// CheckedAt is when F12 last asked.
	CheckedAt int64 `json:"checkedAt"`

	candidate *candidate
}

type candidate struct {
	manifest       *release.Manifest
	raw, signature []byte
	assets         map[string]string
	artifact       release.Artifact
}

// Check looks for newer versions. An answer is good for an hour, or for a minute if a person asks again.
func (u *Updater) Check(ctx context.Context, again bool) (*Offer, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if again {
		return u.check(ctx, feed.Asked)
	}
	return u.check(ctx, feed.Hourly)
}

func (u *Updater) check(ctx context.Context, maxAge time.Duration) (*Offer, error) {
	if o := u.offer.Load(); o != nil && time.Since(u.checked) < maxAge {
		return o, nil
	}
	list, err := u.list(ctx, maxAge)
	if err != nil {
		return nil, fmt.Errorf("look for updates: %w", err)
	}
	offer := &Offer{Running: u.install.Running.String()}
	for _, r := range list { // newest first
		if r.version.Compare(u.install.Running) <= 0 {
			break
		}
		c, err := u.candidate(ctx, r)
		security := c != nil && strings.Contains(c.manifest.Changelog, securityTitle)
		needsImage := errors.Is(err, release.ErrNeedsImage) || u.install.Compatible(r.version) != nil
		switch {
		case needsImage:
			offer.note(r.version)
			offer.ImageSecurity = offer.ImageSecurity || security
		case offer.candidate != nil: // an older one; only whether it was about security matters
		case err != nil:
			return nil, err
		default:
			offer.Install, offer.Changelog, offer.candidate = c.manifest.Version, c.manifest.Changelog, c
		}
		offer.Security = offer.Security || security
	}
	u.checked = time.Now()
	offer.CheckedAt = u.checked.Unix()
	u.offer.Store(offer)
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
