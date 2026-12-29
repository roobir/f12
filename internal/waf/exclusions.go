package waf

// Exceptions for false alarms.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/rulepack"
)

// exclude makes one exception. It has to come before the rules it affects.
func exclude(id int, e model.Exclusion) string {
	match := `SecAction "`
	if e.PathKind != "" {
		operator := map[string]string{"exact": "@streq", "prefix": "@beginsWith"}[e.PathKind]
		match = fmt.Sprintf(`SecRule REQUEST_FILENAME "%s %s" "`, operator, e.Path)
	}
	action := exceptionFor(e.RuleID)
	if e.Target != "" {
		removed := []string{}
		for _, t := range sameThing(e) {
			removed = append(removed, fmt.Sprintf("ctl:ruleRemoveTargetById=%d;%s", e.RuleID, t))
		}
		action = strings.Join(append(removed, decodedToo(e.RuleID, sameThing(e))...), ",")
	}
	return fmt.Sprintf(`%sid:%d,phase:1,t:none,noauditlog,%s"`, match, id, action)
}

// sameThing lists the names under which rules look at one target. A rule reads ARGS, but reports
// that it found something in ARGS_GET or ARGS_POST.
func sameThing(e model.Exclusion) []string {
	bare := e.Bare()
	for _, family := range [][]string{{"ARGS", "ARGS_GET", "ARGS_POST"}, {"ARGS_NAMES", "ARGS_GET_NAMES", "ARGS_POST_NAMES"}} {
		if slices.Contains(family, bare) {
			out := []string{}
			for _, name := range family {
				out = append(out, name+strings.TrimPrefix(e.Target, bare))
			}
			return out
		}
	}
	return []string{e.Target}
}

// exceptionFor switches a rule off. A patch can have several rules for one flaw.
func exceptionFor(rule int) string {
	if patch.IsRule(rule) {
		first, last := patch.RuleIDs(rule)
		return fmt.Sprintf("ctl:ruleRemoveById=%d-%d", first, last)
	}
	if copied := rule - rulepack.CopyOffset; IsCopy(copied) {
		return fmt.Sprintf("ctl:ruleRemoveById=%d,ctl:ruleRemoveById=%d", rule, copied)
	}
	return fmt.Sprintf("ctl:ruleRemoveById=%d", rule)
}
