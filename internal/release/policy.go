package release

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"
)

// ErrNeedsImage means the release exists but only a new container image can deliver it.
var ErrNeedsImage = errors.New("needs a new container image")

// Installation is what the running system can accept.
type Installation struct {
	Image    Version // the version baked into the container image
	Running  Version
	Engine   string
	Platform string // GOOS/GOARCH
}

// TrustedKeys are the keys baked into this binary.
func TrustedKeys() ([]ed25519.PublicKey, error) { return ParseKeys(trusted) }

// Compatible reports whether version may run on top of the image as an overlay. Before 1.0,
// SemVer allows breaking changes in a MINOR release, so there it counts like a MAJOR one.
func (i Installation) Compatible(v Version) error {
	same := v.Major() == i.Image.Major() && (v.Major() > 0 || v.Minor() == i.Image.Minor())
	if !same {
		return fmt.Errorf("F12 %s %w: this container was built for %s", v, ErrNeedsImage, i.Image)
	}
	return nil
}

// Admit decides whether a verified manifest may be installed now and returns its binary.
func (i Installation) Admit(m *Manifest, now time.Time) (Artifact, error) {
	v, err := ParseVersion(m.Version)
	if err != nil {
		return Artifact{}, err
	}
	if err := i.Compatible(v); err != nil {
		return Artifact{}, err
	}
	if m.Engine != i.Engine {
		return Artifact{}, fmt.Errorf("F12 %s %w: it was built for engine %s, this image has %s", v, ErrNeedsImage, m.Engine, i.Engine)
	}
	if v.Compare(i.Running) <= 0 {
		return Artifact{}, fmt.Errorf("F12 %s is not newer than the running version %s", v, i.Running)
	}
	if now.After(m.Expires) {
		return Artifact{}, fmt.Errorf("the offer of F12 %s expired on %s; check for a newer one, and check this server's clock (%s)",
			v, m.Expires.Format(time.DateOnly), now.Format(time.DateOnly))
	}
	a, ok := m.Artifacts[i.Platform]
	if !ok {
		return Artifact{}, fmt.Errorf("F12 %s is not available for %s", v, i.Platform)
	}
	return a, nil
}
