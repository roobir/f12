package release

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"
)

// Set at build time with -ldflags "-X github.com/roobir/f12/internal/release.Current=1.2.3".
var (
	Current = "0.0.0-dev" // this binary's version
	Engine  = "dev"       // the image generation it was built for
	trusted = ""          // comma-separated base64 public keys; empty disables self-update
)

// Version is a complete semantic version without build metadata.
type Version struct{ text string }

// ParseVersion accepts MAJOR.MINOR.PATCH with an optional pre-release. Versions become file
// names, so anything else, including a leading v, is refused.
func ParseVersion(s string) (Version, error) {
	if v := "v" + s; !semver.IsValid(v) || semver.Canonical(v) != v {
		return Version{}, fmt.Errorf("%q is not a semantic version such as 1.4.2", s)
	}
	return Version{s}, nil
}

func (v Version) String() string { return v.text }

// Compare returns -1, 0 or 1 following SemVer precedence, so 1.3.0-rc.1 sorts before 1.3.0.
func (v Version) Compare(o Version) int { return semver.Compare("v"+v.text, "v"+o.text) }

// Major returns the first number.
func (v Version) Major() int { return v.number(0) }

// Minor returns the second number.
func (v Version) Minor() int { return v.number(1) }

// Prerelease reports whether this is a preview build.
func (v Version) Prerelease() bool { return semver.Prerelease("v"+v.text) != "" }

func (v Version) number(i int) int {
	core, _, _ := strings.Cut(v.text, "-")
	n, _ := strconv.Atoi(strings.Split(core, ".")[i]) // ParseVersion guarantees three numbers
	return n
}
