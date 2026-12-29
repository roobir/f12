package waf

import (
	"errors"
	"fmt"
	"sync"

	"github.com/corazawaf/coraza/v3"
	"github.com/corazawaf/coraza/v3/experimental"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/schemas"
	"github.com/roobir/f12/internal/waf/attack"
)

var register sync.Once

// Register prepares Coraza in this process: attacks go to F12, and patterns run on RE2.
func Register() {
	register.Do(func() {
		attack.Register()
		registerRX()
	})
}

// Load builds the filter of one site in this process. An error means that Envoy would refuse the
// same directives.
func Load(s model.Site, p model.WAFProfile, f Filter) (coraza.WAF, error) {
	Register()
	if len(f.Rules.Configs) == 0 { // Coraza would accept that, and protect nothing
		return nil, errors.New("there are no firewall rules")
	}
	if err := schemas.Install(f.Schemas, Schemas(f.endpoints(s))); err != nil {
		return nil, err
	}
	return coraza.NewWAF(coraza.NewWAFConfig().WithDirectives(Directives(s, p, f)))
}

// Check loads the filters of every protected site and reports each one that does not work.
func Check(c *model.Config, in Installation) error {
	var out model.Problems
	for _, s := range c.Sites {
		if !s.Enabled || s.WAF.Mode == model.WAFOff {
			continue
		}
		if !in.Available() {
			out = append(out, problem(s, errors.New("this F12 runs without the firewall module")))
			continue
		}
		for _, f := range in.Filters(c) {
			if err := try(s, c.WAFProfile(s.WAF.ProfileID), f); err != nil {
				out = append(out, problem(s, fmt.Errorf("rules %s: %w", f.Rules.Version, err)))
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	return nil
}

func problem(s model.Site, err error) model.Problem {
	return model.Problem{Kind: "sites", ID: s.ID, Field: "waf", Message: s.Name + ": the attack filter does not load: " + err.Error()}
}

func try(s model.Site, p model.WAFProfile, f Filter) error {
	f.Socket = "" // only Envoy reports
	w, err := Load(s, p, f)
	if err != nil {
		return err
	}
	return Unload(w)
}

// Unload frees what Load has built.
func Unload(w coraza.WAF) error {
	if c, ok := w.(experimental.WAFCloser); ok {
		return c.Close()
	}
	return nil
}
