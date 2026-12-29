package rulepack

// Copies of rules that only report. They look at values that F12 decoded, where nobody knows yet how often harmless text is found.

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Variables stands in the copies for what they look at.
const Variables = "@VARIABLES@"

// CopyOffset is what the number of a copy is smaller by.
const CopyOffset = 500_000

// Original returns the number of the rule that a rule is a copy of.
func Original(id int) (int, bool) {
	from := id + CopyOffset
	return from, from >= 910000 && from < 949000
}

var (
	operator  = regexp.MustCompile(`^\s*SecRule\s+\S+\s+"((?:[^"\\]|\\.)*)"\s+"(.*)"\s*$`)
	transform = regexp.MustCompile(`[\s,"]t:([A-Za-z0-9]+)`)
	message   = regexp.MustCompile(`[\s,"]msg:'([^']*)'`)
	chained   = regexp.MustCompile(`[\s,"]chain\s*(?:,|$)`)
	fromFile  = regexp.MustCompile(`^(!?@pmFromFile) (\S+)$`)
)

// copies returns the rules of level 1 that search parameters and stand alone, for the variables that Variables stands for. dir has their files.
func copies(files map[string][]byte, dir string) string {
	out := map[int]string{}
	wanted := arguments(files)
	each(files, func(id int, directive []byte) {
		m := operator.FindSubmatch(directive)
		if m == nil || !slices.Contains(wanted, id) || !bytes.Contains(directive, []byte("tag:'paranoia-level/1'")) || chained.Match(m[2]) {
			return
		}
		what, actions := string(m[1]), []string{}
		if f := fromFile.FindStringSubmatch(what); f != nil {
			what = f[1] + " " + filepath.Join(dir, f[2])
		}
		for _, t := range transform.FindAllSubmatch(m[2], -1) {
			actions = append(actions, "t:"+string(t[1]))
		}
		text := message.FindSubmatch(m[2])
		if text == nil {
			return
		}
		out[id] = fmt.Sprintf(`SecRule `+Variables+` "%s" "id:%d,phase:2,pass,tag:'deny',severity:2,%s,msg:'%s',logdata:'Matched Data: %%{MATCHED_VAR} found within %%{MATCHED_VAR_NAME}: %%{MATCHED_VAR}'"`,
			what, id-CopyOffset, strings.Join(actions, ","), text[1])
	})
	lines := []string{}
	for _, id := range wanted {
		if out[id] != "" {
			lines = append(lines, out[id])
		}
	}
	return strings.Join(lines, "\n")
}
