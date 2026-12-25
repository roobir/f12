package waf

// Pattern matching for Coraza. Go's own engine is good at short values, but needs 370 ms of
// processor time for a request body of 117 KB; RE2 needs about 25. RE2 runs as WebAssembly behind
// a lock, which makes it slow for many short values on several cores. So each does what it is
// good at.
//
// RE2 matches byte by byte, as ModSecurity does, for which the Core Rule Set is written. In UTF-8
// mode nothing in a pattern would match a broken character, so one of them could hide an attack.
//
// Coraza's own shortcut, SecRxPreFilter, stays off: with Coraza 3.8.1 it makes rules 932311 and
// 942220 overlook attacks. TestCoreRuleSetRegression compares this file with Coraza's original.

import (
	"regexp"

	"github.com/corazawaf/coraza/v3/experimental/plugins"
	"github.com/corazawaf/coraza/v3/experimental/plugins/plugintypes"
	re2 "github.com/wasilibs/go-re2"
	"github.com/wasilibs/go-re2/experimental"
	"rsc.io/binaryregexp"
)

// longValue is the length in bytes from which RE2 is used. With 950 parameters of 120 bytes, the
// worst that fits into a request, 32 means 105 ms and 128 means 480.
const longValue = 32

// maxGroups is how many parts of a match rules can use, TX.0 to TX.8, as in Coraza.
const maxGroups = 9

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

// highByte finds patterns that are about bytes instead of characters.
var highByte = regexp.MustCompile(`\\x\{?0*[89a-fA-F][0-9a-fA-F]\}?`)

func compileRX(pattern string) (*rx, error) {
	pattern = "(?sm)" + pattern // the modes Coraza sets
	long, err := experimental.CompileLatin1(pattern)
	if err != nil {
		return nil, err
	}
	if highByte.MatchString(pattern) {
		short, err := binaryregexp.Compile(pattern)
		return &rx{short, long}, err
	}
	short, err := regexp.Compile(pattern)
	return &rx{short, long}, err
}

func (r *rx) Evaluate(tx plugintypes.TransactionState, value string) bool {
	expr := r.short
	if len(value) >= longValue {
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

var _ matcher = (*re2.Regexp)(nil)
