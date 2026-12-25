package waf

// Rules on trial report and never block.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

// Settings are tried with both packs, and rules on trial never block.
func TestTrial(t *testing.T) {
	f := rules(t)
	c := &model.Config{Sites: []model.Site{site(model.WAFBlock)}}
	c.Sites[0].Enabled = true
	broken := f.Rules
	broken.Version, broken.Dir = "9.9.9", t.TempDir()
	if err := Check(c, Installation{Active: f.Rules, Staged: f.Rules}); err != nil {
		t.Errorf("good rules: %v", err)
	}
	if err := Check(c, Installation{Active: f.Rules, Staged: broken}); err == nil || !strings.Contains(err.Error(), "9.9.9") {
		t.Errorf("broken rules on trial: %v", err)
	}
	f.Trial = true
	if d := Directives(c.Sites[0], model.WAFProfile{Paranoia: 1, Threshold: 5, BodyKB: 1, RejectLarger: true}, f); !strings.Contains(d, "SecRuleEngine DetectionOnly") || !strings.Contains(d, "ProcessPartial") {
		t.Error("rules on trial could block")
	}
}
