package e2e

// The firewall rules of a rig, and packs made for it.

import (
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/waf"
	"github.com/roobir/f12/internal/waf/attack"
)

// guarded switches the attack filter of a site on, where the test has one.
func (r *rig) guarded(s model.Site) model.Site {
	if r.filters() {
		s.WAF.Mode = model.WAFBlock
	}
	return s
}

// filters reports whether F12_MODULES and F12_RULES name the parts of the attack filter.
func (r *rig) filters() bool { return os.Getenv("F12_MODULES") != "" && os.Getenv("F12_RULES") != "" }

func (r *rig) openRules() waf.Installation {
	r.t.Helper()
	if r.key == nil {
		_, r.key, _ = ed25519.GenerateKey(nil)
	}
	running, _ := release.ParseVersion("0.1.0")
	opt := rules.Options{Store: r.store, Keys: []ed25519.PublicKey{r.key.Public().(ed25519.PublicKey)}, Running: running,
		Dir: rulepack.Dir(r.dir), Socket: filepath.Join(r.dir, attack.Socket)}
	if r.filters() {
		opt.Image = os.Getenv("F12_RULES")
	}
	var err error
	if r.rules, err = rules.New(context.Background(), opt); err != nil {
		r.t.Fatal(err)
	}
	in, err := r.rules.Installation(context.Background())
	if err != nil {
		r.t.Fatal(err)
	}
	return in
}

// newer returns the rules of the rig with a higher version and one more file, signed.
func (r *rig) newer(version, extra string) []byte {
	r.t.Helper()
	dir := r.t.TempDir()
	if err := errors.Join(os.CopyFS(filepath.Join(dir, "rules"), os.DirFS(filepath.Join(os.Getenv("F12_RULES"), "rules"))),
		os.WriteFile(filepath.Join(dir, "rules", "REQUEST-942-EXTRA.conf"), []byte(extra+"\n"), 0o600)); err != nil {
		r.t.Fatal(err)
	}
	p, err := rulepack.FromDir(dir, rulepack.Manifest{Version: version, Expires: time.Now().Add(time.Hour)})
	if err != nil {
		r.t.Fatal(err)
	}
	p.Sign(r.key)
	archive, err := p.Archive()
	if err != nil {
		r.t.Fatal(err)
	}
	return archive
}
