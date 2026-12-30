package model

// What virtual patches do, on all sites with an attack filter. A site can choose for itself with SiteWAF.Patches, and makes an
// exception for one patch with an Exclusion.

import "slices"

// What happens to requests that match a virtual patch.
const (
	PatchOff   = "off"
	PatchWatch = "watch" // reports them
	PatchBlock = "block" // also on a site that is learning
)

// Patches are the decisions about virtual patches.
type Patches struct {
	// New is for all patches without a decision, on sites without a choice. Empty means watch.
	New string `json:"new,omitempty"`
	// Modes are the decisions, by ID. One for a patch that this F12 does not know does nothing.
	Modes map[string]string `json:"modes,omitempty"`
}

// Mode returns what the patch with this ID does. A cautious one never blocks because of the choice for new ones.
func (p *Patches) Mode(id string, cautious bool) string {
	if p == nil {
		return PatchWatch
	}
	if mode := p.Modes[id]; mode != "" {
		return mode
	}
	if p.New == "" || cautious && p.New == PatchBlock {
		return PatchWatch
	}
	return p.New
}

// OnSite returns what the patch does on a site with a choice of its own, which counts for more than the choice for all
// sites. Only a decision about the patch itself is stronger: one that somebody turned off stays off, and a cautious one
// only blocks where somebody chose that.
func (p *Patches) OnSite(choice, id string, cautious bool) string {
	decided := ""
	if p != nil {
		decided = p.Modes[id]
	}
	switch {
	case choice == "" || decided == PatchOff:
		return p.Mode(id, cautious)
	case choice == PatchBlock && cautious && decided == "":
		return PatchWatch
	case choice == PatchBlock && cautious:
		return decided
	}
	return choice
}

func (p *Patches) validate(k checker) {
	if p == nil {
		return
	}
	known := []string{PatchOff, PatchWatch, PatchBlock}
	k.check(p.New == "" || slices.Contains(known, p.New), "patches", "unknown choice %q for new virtual patches", p.New)
	for id, mode := range p.Modes {
		k.check(len(id) <= 40 && slices.Contains(known, mode), "patches", "virtual patch %s: unknown choice %q", id, mode)
	}
}
