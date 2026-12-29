package model

// Attack filtering: how a site is protected, and what it makes exceptions for.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/patch"
)

// Filter modes of a site.
const (
	WAFOff   = ""
	WAFLearn = "learn" // reports what it would block
	WAFBlock = "block"
	// WAFPatches looks for nothing but the flaws that virtual patches know. It costs much less than the others.
	WAFPatches = "patches"
)

// SiteWAF is the attack filter of one site. An empty profile means DefaultWAFProfile.
type SiteWAF struct {
	Mode       string      `json:"mode"`
	ProfileID  string      `json:"profileId,omitempty"`
	Exclusions []Exclusion `json:"exclusions,omitempty"`
	// App is the ID of what tells the filter what is normal for this site. Empty is any other app.
	App string `json:"app,omitempty"`
	// Patches is what virtual patches do on this site: block, watch or off. Empty is the same as on all sites.
	Patches string `json:"patches,omitempty"`
}

// Exclusion keeps one rule from looking at something that is fine on this site.
type Exclusion struct {
	RuleID int `json:"ruleId"`
	// Target is what the rule must ignore, such as ARGS:comment; empty switches the rule off.
	Target string `json:"target,omitempty"`
	// PathKind is empty for every page, or exact or prefix.
	PathKind string `json:"pathKind,omitempty"`
	Path     string `json:"path,omitempty"`
	Note     string `json:"note,omitempty"`
}

// WAFProfile tunes the attack filter for the sites that use it.
type WAFProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Paranoia 1 suits most sites; 4 finds the most and also raises the most false alarms.
	Paranoia int `json:"paranoia"`
	// Threshold is the score that blocks a request. A critical rule counts 5.
	Threshold int `json:"threshold"`
	// BodyKB is how much of a request body is inspected.
	BodyKB int `json:"bodyKb"`
	// RejectLarger blocks larger bodies instead of letting the rest through uninspected.
	RejectLarger bool `json:"rejectLarger"`
}

// DefaultWAFProfile is for sites that do not choose one.
var DefaultWAFProfile = WAFProfile{Paranoia: 1, Threshold: 5, BodyKB: 128}

// WAFProfile returns the profile with an ID, or the default one.
func (c *Config) WAFProfile(id string) WAFProfile {
	for _, p := range c.WAF {
		if p.ID == id {
			return p
		}
	}
	return DefaultWAFProfile
}

// MaxBodyKB stays below the 1 MB that Envoy can hold back while a body is inspected.
const MaxBodyKB = 512

// maxExclusions keeps the filter fast; a site that needs more should lower its level.
const maxExclusions = 200

// Exclusions end up inside firewall directives, and one-click exclusions take their text from what
// an attacker sent. These expressions therefore leave no way to end the directive.
var (
	exclusionTarget = regexp.MustCompile(`^(ARGS|ARGS_GET|ARGS_POST|ARGS_NAMES|ARGS_GET_NAMES|ARGS_POST_NAMES|FILES|FILES_NAMES|REQUEST_BODY|REQUEST_COOKIES|` +
		`REQUEST_COOKIES_NAMES|REQUEST_FILENAME|REQUEST_BASENAME|REQUEST_HEADERS|REQUEST_HEADERS_NAMES|REQUEST_LINE|REQUEST_URI|REQUEST_URI_RAW|XML)(:[A-Za-z0-9_.@$\[\]-]{1,128})?$`)
	exclusionPath = regexp.MustCompile(`^/[A-Za-z0-9_.~!$&()*+=:@/-]{0,500}$`)
)

// Excludable reports whether a rule may be switched off. Others only add up scores or set up the
// rest, so switching them off would silently disable the whole filter.
func Excludable(ruleID int) bool {
	return ruleID >= 200002 && ruleID <= 200009 || ruleID == 200014 || ruleID == 200015 || ruleID >= 910000 && ruleID < 949000 || patch.IsRule(ruleID)
}

func (w SiteWAF) validate(k checker, kind string, profiles, apps map[string]bool) {
	k.check(slices.Contains([]string{WAFOff, WAFLearn, WAFBlock, WAFPatches}, w.Mode), "waf", "unknown attack filter mode %q", w.Mode)
	k.check(w.Mode == WAFOff || kind == KindHTTP, "waf", "the attack filter needs a site that F12 decrypts")
	k.check(w.ProfileID == "" || profiles[w.ProfileID], "waf", "the attack filter profile no longer exists")
	k.check(w.App == "" || apps[w.App], "waf", "the app that the attack filter knows this site as no longer exists")
	k.check(slices.Contains([]string{"", PatchOff, PatchWatch, PatchBlock}, w.Patches), "waf", "unknown choice %q for virtual patches", w.Patches)
	k.check(w.Mode != WAFPatches || w.Patches != PatchOff, "waf", "the attack filter has nothing to do: it only uses virtual patches, and they are off for this site")
	k.check(len(w.Exclusions) <= maxExclusions, "waf", "a site can have %d exceptions; use a lower level instead", maxExclusions)
	for _, e := range w.Exclusions {
		if err := e.Check(); err != nil {
			k.bad("waf", "%v", err)
		}
	}
}

// Check reports why an exclusion cannot be used.
func (e Exclusion) Check() error {
	switch {
	case !Excludable(e.RuleID):
		return fmt.Errorf("rule %d cannot be excluded", e.RuleID)
	case e.Target != "" && patch.IsRule(e.RuleID):
		return fmt.Errorf("rule %d belongs to a virtual patch, which can only be switched off as a whole", e.RuleID)
	case e.Target != "" && !exclusionTarget.MatchString(e.Target):
		return fmt.Errorf("rule %d: %q cannot be excluded by name", e.RuleID, e.Target)
	case !slices.Contains([]string{"", "exact", "prefix"}, e.PathKind):
		return fmt.Errorf("rule %d: choose where the exclusion applies", e.RuleID)
	case (e.PathKind == "") != (e.Path == ""):
		return fmt.Errorf("rule %d: enter a path, or choose every page", e.RuleID)
	case e.Path != "" && !exclusionPath.MatchString(e.Path):
		return fmt.Errorf("rule %d: the path has characters that cannot be used here", e.RuleID)
	}
	return nil
}

func (p WAFProfile) validate(k checker) {
	k.check(p.Paranoia >= 1 && p.Paranoia <= 4, "paranoia", "the paranoia level must be 1-4")
	k.check(p.Threshold >= 1 && p.Threshold <= 1000, "threshold", "the blocking score must be 1-1000")
	k.check(p.BodyKB >= 1 && p.BodyKB <= MaxBodyKB, "bodyKb", "inspect between 1 and %d KB of a body", MaxBodyKB)
}

// Same reports whether two exclusions do the same thing.
func (e Exclusion) Same(other Exclusion) bool {
	e.Note, other.Note = "", ""
	return e == other
}

// Bare is the collection of a target, without the name inside it.
func (e Exclusion) Bare() string {
	bare, _, _ := strings.Cut(e.Target, ":")
	return bare
}
