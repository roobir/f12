package rules

// A service with pretend proxies, and rule packs to feed it.

import (
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/waf"
)

// proxies stands in for package control.
type proxies struct {
	running waf.Installation
	refuse  error
	config  model.Config
}

func (p *proxies) Active() (*store.Snapshot, string) { return &store.Snapshot{Config: &p.config}, "" }
func (p *proxies) UseRules(ctx context.Context, in waf.Installation, save func(context.Context) error) error {
	if p.refuse != nil {
		return p.refuse
	}
	p.running = in
	return save(ctx)
}

type rig struct {
	*testing.T
	*Service
	proxies *proxies
	key     ed25519.PrivateKey
}

func newRig(t *testing.T) *rig {
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, t.TempDir(), box)
	pub, key, _ := ed25519.GenerateKey(nil)
	running, _ := release.ParseVersion("0.2.0")
	r := &rig{T: t, key: key, proxies: &proxies{}}
	r.Service = &Service{Options: Options{Store: st, Keys: []ed25519.PublicKey{pub}, Running: running, Dir: t.TempDir()}}
	r.restart("4.25.3")
	return r
}

// rulesIn writes rules with one ID per version, and one that all share.
func (r *rig) rulesIn(version string) string {
	r.Helper()
	dir := r.TempDir()
	id := strings.ReplaceAll(version, ".", "")
	if err := errors.Join(os.Mkdir(filepath.Join(dir, "rules"), 0o700), os.WriteFile(filepath.Join(dir, "VERSION"), []byte(version), 0o600),
		os.WriteFile(filepath.Join(dir, "rules", "A.conf"), []byte("SecAction \"id:1\"\nSecAction \"id:"+id+"\"\n"), 0o600)); err != nil {
		r.Fatal(err)
	}
	return dir
}

// restart is what a new image with these rules does.
func (r *rig) restart(version string) {
	r.Helper()
	opt := r.Options
	opt.Image = r.rulesIn(version)
	s, err := New(r.Context(), opt)
	if err != nil {
		r.Fatal(err)
	}
	if r.proxies.running, err = s.Installation(r.Context()); err != nil {
		r.Fatal(err)
	}
	s.Control, r.Service = r.proxies, s
}

func (r *rig) signed(version string) []byte {
	r.Helper()
	p, err := rulepack.FromDir(r.rulesIn(version), rulepack.Manifest{Expires: time.Now().Add(time.Hour), Changelog: "about " + version})
	if err != nil {
		r.Fatal(err)
	}
	p.Sign(r.key)
	archive, err := p.Archive()
	if err != nil {
		r.Fatal(err)
	}
	return archive
}

func (r *rig) uses(active, staged string) {
	r.Helper()
	st, err := r.Status(r.Context())
	if err != nil {
		r.Fatal(err)
	}
	onTrial := ""
	if st.Staged != nil {
		onTrial = st.Staged.Version
	}
	if st.Active.Version != active || onTrial != staged || r.proxies.running.Active.Version != active || r.proxies.running.Staged.Version != staged {
		r.Errorf("in use %q and on trial %q, the proxies have %q and %q; wanted %q and %q", st.Active.Version, onTrial,
			r.proxies.running.Active.Version, r.proxies.running.Staged.Version, active, staged)
	}
}

func (r *rig) must(err error) {
	r.Helper()
	if err != nil {
		r.Fatal(err)
	}
}

func (r *rig) refused(what string, err error) {
	r.Helper()
	if !errors.Is(err, ErrInvalid) {
		r.Errorf("%s: %v", what, err)
	}
}
