package waf

// Recognising an address, in the rules and in the rest of F12.

import (
	"fmt"
	"regexp"
	"strings"
)

// place recognises an address: the whole path, and then parts of it that have a pattern of their own. Inside the expression for the
// path, such a pattern could also match a slash, and its ^ and $ would mean the ends of the path.
type place struct {
	path  string
	parts []string
}

func (m place) key() string { return m.path + "\n" + strings.Join(m.parts, "\n") }

// match does what the rules do.
func (m place) match(path string) bool {
	re, err := regexp.Compile("(?s)" + m.path)
	if err != nil {
		return false
	}
	found := re.FindStringSubmatch(path)
	if found == nil {
		return false
	}
	for i, p := range m.parts {
		if one, err := regexp.Compile("(?s)" + p); err != nil || i+1 >= len(found) || !one.MatchString(found[i+1]) {
			return false
		}
	}
	return true
}

// rule returns the directives that do something for this address in phase 1.
func (m place) rule(id int, actions string) string {
	const quiet = "phase:1,pass,nolog,noauditlog,t:none,"
	if len(m.parts) == 0 {
		return fmt.Sprintf(`SecRule REQUEST_FILENAME "@rx %s" "id:%d,%s%s"`, m.path, id, quiet, actions)
	}
	out := fmt.Sprintf(`SecRule REQUEST_FILENAME "@rx %s" "id:%d,%scapture,chain"`, m.path, id, quiet)
	for i, p := range m.parts {
		then := "chain"
		if i == len(m.parts)-1 {
			then = actions
		}
		out += fmt.Sprintf("\n"+`  SecRule TX:%d "@rx %s" "t:none,%s"`, i+1, p, then)
	}
	return out
}
