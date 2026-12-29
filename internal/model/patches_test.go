package model

import "testing"

func TestWhatAPatchDoesOnASite(t *testing.T) {
	all := &Patches{New: PatchWatch, Modes: map[string]string{"off": PatchOff, "careful": PatchBlock}}
	for _, c := range []struct {
		choice, id string
		cautious   bool
		want       string
	}{
		{"", "a", false, PatchWatch},
		{PatchBlock, "a", false, PatchBlock},
		{PatchBlock, "a", true, PatchWatch}, // it can stop harmless requests, and nobody chose that
		{PatchBlock, "careful", true, PatchBlock},
		{PatchBlock, "off", false, PatchOff},
		{PatchWatch, "careful", true, PatchWatch},
		{PatchWatch, "off", false, PatchOff},
		{PatchOff, "careful", true, PatchOff},
	} {
		if got := all.OnSite(c.choice, c.id, c.cautious); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
	if got := (*Patches)(nil).OnSite(PatchBlock, "a", false); got != PatchBlock {
		t.Errorf("without decisions for all sites: %s", got)
	}
	for _, w := range []SiteWAF{{Mode: WAFLearn, Patches: "x"}, {Mode: WAFPatches, Patches: PatchOff}} {
		var out Problems
		w.validate(checker{"sites", "s", "s", &out}, KindHTTP, nil, nil, nil)
		if len(out) == 0 {
			t.Errorf("accepted %+v", w)
		}
	}
}
