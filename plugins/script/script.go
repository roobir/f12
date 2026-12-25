// Package script wraps the scripts that operators write for their sites, so that they can change
// requests and answers but not reach anything else.
package script

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed guard.lua
var guard string

// Source is one script. Refuse answers with an error if it fails; otherwise the request goes on.
type Source struct {
	Name, Text string
	Refuse     bool
}

// Join returns the program for Envoy that runs scripts one after the other.
func Join(sources []Source) string {
	var out strings.Builder
	out.WriteString(guard)
	for _, s := range sources {
		fmt.Fprintf(&out, "\nadd(%s, %t, %s)", quote(s.Name), s.Refuse, quote(s.Text))
	}
	return out.String()
}

// quote writes a text as a Lua string with nothing in it that Lua could take for anything else.
func quote(s string) string {
	var out strings.Builder
	out.WriteByte('"')
	for i := range len(s) {
		if b := s[i]; b < ' ' || b > '~' || b == '"' || b == '\\' {
			fmt.Fprintf(&out, `\%03d`, b)
		} else {
			out.WriteByte(b)
		}
	}
	out.WriteByte('"')
	return out.String()
}
