package waf

import (
	"strings"
	"testing"
)

// Both engines must give the answer that ModSecurity gives, for short values and for long ones.
func TestPatterns(t *testing.T) {
	for _, c := range []struct {
		pattern, value string
		want           bool
	}{
		{`a\sb`, "a\vb", true},
		{`a\Sb`, "a\vb", false},
		{`a[\s]b`, "a\vb", true},
		{`a[^\s]b`, "a\vb", false},
		{`a[\S]b`, "a\vb", false},
		{`a[x\S]b`, "a-b", true},
		{`a[]\s]b`, "a\vb", true},
		{`a[[:alpha:]\s]b`, "a\vb", true},
		{`a\\sb`, `a\sb`, true},
		{`a\\sb`, "a\\\vb", false},
		{`\Q\s[\E\s`, "\\s[\v", true},
		{`^b`, "a\nb", false},
		{`a$`, "a\nb", false},
		{`(?m)^b`, "a\nb", true},
		{`a.b`, "a\nb", true},
		{`^a.{2}b$`, "a\u00e9b", true}, // two bytes, one character
		{`(?i)^k$`, "\u212a", false},   // the sign for kelvin
		{`a\xffb`, "a\xffb", true},
		{`a[^\x00-\x7f]{2}b`, "a\u00e9b", true},
	} {
		r, err := compileRX(c.pattern)
		if err != nil {
			t.Errorf("%s: %v", c.pattern, err)
			continue
		}
		if got := r.long.MatchString(c.value); got != c.want {
			t.Errorf("RE2: %s on %q is %v", c.pattern, c.value, got)
		}
		if got := r.short.MatchString(c.value); isASCII(c.value) && got != c.want {
			t.Errorf("Go: %s on %q is %v", c.pattern, c.value, got)
		}
	}
	if _, err := compileRX("a%{tx.b}"); err == nil || !strings.Contains(err.Error(), "variables") {
		t.Errorf("a pattern with a variable: %v", err)
	}
	if _, err := compileRX("a%{2}"); err != nil {
		t.Errorf("a repeated percent sign: %v", err)
	}
}
