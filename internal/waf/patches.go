package waf

// Virtual patches in the filter of a site.

import (
	"fmt"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/waf/attack"
)

// rawBody makes the engine keep bodies of a kind that it does not take apart. The number is for local use.
const rawBody = `SecRule REQBODY_PROCESSOR "!@rx ^(?i:urlencoded|multipart|xml|json)$" "id:190900,phase:1,t:none,noauditlog,ctl:requestBodyProcessor=RAW"`

// Catalogue returns the virtual patches that this F12 knows.
func (in Installation) Catalogue() *patch.Catalogue {
	if in.Patches != nil {
		return in.Patches
	}
	return patch.BuiltIn()
}

// Patches returns the directives of all virtual patches that are not off, for sites with one choice. Empty is the choice for all sites.
func Patches(c *patch.Catalogue, set *model.Patches, choice string) string {
	var lines []string
	raw := false
	for _, p := range c.Patches {
		mode := set.OnSite(choice, p.ID, p.Caution != "")
		if mode == model.PatchOff {
			continue
		}
		raw = raw || p.NeedsRawBody()
		lines = append(lines, p.Directives(mode == model.PatchBlock))
	}
	if raw {
		lines = append([]string{rawBody}, lines...)
	}
	return strings.Join(lines, "\n")
}

// patchesBySite makes the directives once for each choice that a site made.
func patchesBySite(c *patch.Catalogue, config *model.Config) map[string]string {
	out := map[string]string{"": Patches(c, config.Settings.Patches, "")}
	for _, s := range config.Sites {
		if _, done := out[s.WAF.Patches]; !done {
			out[s.WAF.Patches] = Patches(c, config.Settings.Patches, s.WAF.Patches)
		}
	}
	return out
}

// onlyPatches is the filter of a site that wants nothing else. The engine only detects, as on a site that is learning:
// a patch that blocks says so itself.
func onlyPatches(s model.Site, p model.WAFProfile, f Filter) string {
	lines := []string{prepare,
		"SecAuditLog " + attack.Target(f.Socket, s.ID, ""),
		"SecRuleEngine DetectionOnly",
		fmt.Sprintf("SecRequestBodyLimit %d", p.BodyKB<<10),
		fmt.Sprintf("SecRequestBodyInMemoryLimit %d", p.BodyKB<<10),
		"SecRequestBodyLimitAction ProcessPartial"}
	_, _, _, rules := appSetup(f.app(s))
	lines = append(lines, rules...)
	for i, e := range s.WAF.Exclusions {
		if patch.IsRule(e.RuleID) {
			lines = append(lines, exclude(100001+i, e))
		}
	}
	known, _ := endpoints(s, f.endpoints(s), f.Schemas)
	lines = append(lines, known...)
	lines = append(lines, f.record(s))
	return strings.Join(append(lines, f.Patches[s.WAF.Patches]), "\n")
}
