package rulepack

// Reading the rules just enough to know their numbers.

import (
	"bytes"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	ruleID    = regexp.MustCompile(`["',\s]id:'?(\d+)`)
	logAction = regexp.MustCompile(`[",\s]log\s*[",]`)
)

// IDs returns the numbers of all rules. Coraza ignores an exception for a rule that does not exist, so
// somebody has to compare.
func (p *Pack) IDs() map[int]bool {
	out := map[int]bool{}
	each(p.files, func(id int, _ []byte) { out[id] = true })
	return out
}

// loud lists the rules that insist on writing to the error log.
func loud(files map[string][]byte) []int {
	out := []int{}
	each(files, func(id int, directive []byte) {
		if logAction.Match(directive) {
			out = append(out, id)
		}
	})
	slices.Sort(out)
	return out
}

var target = regexp.MustCompile(`^\s*SecRule\s+(\S+)`)

// arguments lists the rules that search the values of parameters.
func arguments(files map[string][]byte) []int {
	out := []int{}
	each(files, func(id int, directive []byte) {
		if m := target.FindSubmatch(directive); m != nil && id >= 910000 && id < 949000 && slices.Contains(strings.Split(string(m[1]), "|"), "ARGS") {
			out = append(out, id)
		}
	})
	slices.Sort(out)
	return out
}

// each finds all directives with a number. A directive goes on after a backslash at the end of a line.
func each(files map[string][]byte, do func(id int, directive []byte)) {
	for name, body := range files {
		if !strings.HasSuffix(name, ".conf") {
			continue
		}
		directive := []byte{}
		for line := range bytes.Lines(body) {
			line = bytes.TrimSpace(line)
			if bytes.HasPrefix(line, []byte("#")) {
				continue
			}
			rest, more := bytes.CutSuffix(line, []byte("\\"))
			if directive = append(append(directive, rest...), ' '); more {
				continue
			}
			if m := ruleID.FindSubmatch(directive); m != nil {
				if id, err := strconv.Atoi(string(m[1])); err == nil {
					do(id, directive)
				}
			}
			directive = directive[:0]
		}
	}
}
