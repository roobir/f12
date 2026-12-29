package exam

import (
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/waf"
)

// Ordinary requests, and also attacks of other kinds, are none of the business of a virtual patch.
func TestPatchesLeaveOrdinaryRequestsAlone(t *testing.T) {
	modes := &model.Patches{Modes: map[string]string{}}
	for _, p := range patch.BuiltIn().Patches {
		modes.Modes[p.ID] = model.PatchBlock // also those that need care
	}
	f, byApp, ordinary := rules(t), map[string][]Case{}, 0
	f.Patches = map[string]string{"": waf.Patches(patch.BuiltIn(), modes, "")}
	for _, c := range Cases() {
		if !c.Attack() {
			byApp[c.App] = append(byApp[c.App], c)
			ordinary++
		}
	}
	for app, cases := range byApp {
		out, err := ask(t.Context(), model.Site{ID: "s", WAF: model.SiteWAF{Mode: model.WAFPatches, App: app}}, model.DefaultWAFProfile, f, "example.com", cases)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range cases {
			if out[i].stopped || len(out[i].rules) > 0 {
				t.Errorf("%s: %s %s is found by %v", c.ID, c.Method, c.Path, out[i].rules)
			}
		}
	}
	t.Logf("%d ordinary requests", ordinary)
}
