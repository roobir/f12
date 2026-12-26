package waf

// Pattern matching for Coraza. Go's own engine is good at short values, but needs 370 ms of
// processor time for a request body of 117 KB; RE2 needs about 25. RE2 runs as WebAssembly behind
// a lock, which makes it slow for many short values on several cores. So each does what it is
// good at.
//
// Patterns match byte by byte, as in ModSecurity, for which the Core Rule Set is written. If they
// matched characters, one broken character or a few Arabic letters could hide an attack. Go's engine
// only knows characters, so it gets only ASCII, where both are the same.
//
// Coraza's own shortcut, SecRxPreFilter, stays off: with Coraza 3.8.1 it made rules 932311 and
// 942220 overlook attacks. TestCoreRuleSetRegression compares this file with Coraza's original.

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/corazawaf/coraza/v3/experimental/plugins"
	"github.com/corazawaf/coraza/v3/experimental/plugins/macro"
	"github.com/corazawaf/coraza/v3/experimental/plugins/plugintypes"
	re2 "github.com/wasilibs/go-re2"
	"github.com/wasilibs/go-re2/experimental"
)

// longValue is the length in bytes from which RE2 is used. With 950 parameters of 120 bytes, the
// worst that fits into a request, 32 means 105 ms and 128 means 480.
const longValue = 32

// maxGroups is how many parts of a match rules can use, TX.0 to TX.9, as in Coraza.
const maxGroups = 10

type matcher interface {
	MatchString(s string) bool
	FindStringSubmatchIndex(s string) []int
}

type rx struct{ short, long matcher }

func registerRX() {
	plugins.RegisterOperator("rx", func(o plugintypes.OperatorOptions) (plugintypes.Operator, error) {
		if o.Memoizer == nil {
			return compileRX(o.Arguments)
		}
		// Many sites share the same patterns.
		r, err := o.Memoizer.Do("f12-rx:"+o.Arguments, func() (any, error) { return compileRX(o.Arguments) })
		if err != nil {
			return nil, err
		}
		return r.(*rx), nil
	})
}

func compileRX(pattern string) (*rx, error) {
	if hasMacro(pattern) { // it would never match, without a word
		return nil, errors.New("patterns with variables are not supported")
	}
	// "." also matches a line break; ^ and $ are the ends of the whole value, not of a line.
	pattern = "(?s)" + withVerticalTab(pattern)
	long, err := experimental.CompileLatin1(pattern)
	if err != nil {
		return nil, err
	}
	short, err := regexp.Compile(pattern)
	return &rx{short, long}, err
}

func hasMacro(pattern string) bool {
	if !strings.Contains(pattern, "%{") {
		return false
	}
	m, err := macro.NewMacro(pattern) // refuses what only looks like one, such as %{2}
	if err != nil {
		return false
	}
	e, ok := m.(interface{ IsExpandable() bool })
	return ok && e.IsExpandable()
}

var (
	escaped = regexp.MustCompile(`(?s)\\.`)
	// \Q...\E is plain text. A set in brackets can hold escaped characters and names such as [:alpha:].
	escapedOrSet = regexp.MustCompile(`(?s)\\Q.*?(?:\\E|$)|\\.|\[\^?\]?(?:\\.|\[:\^?[a-z]+:\]|[^\]\\])*\]`)
)

// withVerticalTab adds the vertical tab to \s and takes it out of \S. In PCRE it is a space, in
// Go and RE2 it is not, so it could separate the words of an attack.
func withVerticalTab(pattern string) string {
	return escapedOrSet.ReplaceAllStringFunc(pattern, func(s string) string {
		switch {
		case s == `\s`:
			return `[\s\v]`
		case s == `\S`:
			return `[^\s\v]`
		case s[0] == '[':
			return escaped.ReplaceAllStringFunc(s, func(e string) string {
				switch e {
				case `\s`:
					return `\s\v`
				case `\S`:
					return `\x00-\x08\x0e-\x1f!-\xff`
				}
				return e
			})
		}
		return s
	})
}

func (r *rx) Evaluate(tx plugintypes.TransactionState, value string) bool {
	expr := r.short
	if len(value) >= longValue || !isASCII(value) {
		expr = r.long
	}
	if !tx.Capturing() {
		return expr.MatchString(value)
	}
	at := expr.FindStringSubmatchIndex(value)
	if at == nil {
		return false
	}
	for i := range min(len(at)/2, maxGroups) {
		part := ""
		if at[2*i] >= 0 {
			part = value[at[2*i]:at[2*i+1]]
		}
		tx.CaptureField(i, part)
	}
	return true
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

var _ matcher = (*re2.Regexp)(nil)
