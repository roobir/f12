// Package attack describes requests that the firewall blocked, or would have blocked while it is
// learning, and carries them from the module inside Envoy to F12.
package attack

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Event is one such request.
type Event struct {
	At   int64  `json:"at"` // Unix milliseconds
	Site string `json:"site"`
	// Trial is the version of rules that are only being tried; empty for the rules in use.
	Trial   string `json:"trial,omitempty"`
	Request string `json:"request"` // the reference a visitor sees on the block page
	Client  string `json:"client"`
	Host    string `json:"host"`
	Method  string `json:"method"`
	Path    string `json:"path"` // without the query, which may hold secrets
	Blocked bool   `json:"blocked"`
	Score   int    `json:"score"` // zero when a single rule decided
	Rules   []Rule `json:"rules"`
	// Dropped counts events lost before this one, because there were too many at once.
	Dropped int64 `json:"dropped,omitempty"`
}

// Rule is one rule that matched, and what it matched.
type Rule struct {
	ID       int    `json:"id"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
	Target   string `json:"target,omitempty"` // such as ARGS:q; empty when the rule does not say
	Value    string `json:"value,omitempty"`
}

const (
	maxValue = 200
	maxPath  = 500
	maxRules = 20
	// Hidden stands for a value that nobody may see.
	Hidden = "(hidden)"
)

// secretName finds names whose values must never be stored; secretPair finds them inside other text.
const secretWords = `pass|pwd|token|secret|api[-_]?key|authorization|cookie|session|credential|assertion|signature|otp|jwt|bearer|[-_]auth`

var (
	secretName = regexp.MustCompile(`(?i)` + secretWords)
	secretPair = regexp.MustCompile(`(?i)([\w.\[\]-]*(?:` + secretWords + `)[\w.\[\]-]*["']?\s*[:=]\s*)("[^"]*"?|'[^']*'?|[^&\s;,}]+)`)
	// The first "found within" counts: a visitor who sends these words must not choose the target.
	found = regexp.MustCompile(`(?s)^Matched Data: .*? found within ([A-Z_]+(?::.*?)?): (.*)$`)
)

// Rules with these numbers tell what a request looked like, see package learn.
const (
	FirstShape = 899_000
	lastShape  = 899_007
)

// IsShapeRule reports whether a rule tells what a request looked like.
func IsShapeRule(id int) bool { return id >= FirstShape && id <= lastShape }

// IsShape reports whether an event has such a rule. It can also be an attack.
func (e Event) IsShape() bool {
	return slices.ContainsFunc(e.Rules, func(r Rule) bool { return IsShapeRule(r.ID) })
}

// matched takes apart what the Core Rule Set logs about a match, without keeping secrets.
func matched(data string) (target, value string) {
	value = data
	if m := found.FindStringSubmatch(data); m != nil {
		target, value = m[1], m[2]
	}
	if secretName.MatchString(target) || target == "REQUEST_COOKIES" || strings.HasPrefix(target, "REQUEST_COOKIES:") {
		return clip(target, maxValue), Hidden
	}
	return clip(target, maxValue), clip(secretPair.ReplaceAllString(value, "${1}"+Hidden), maxValue)
}

// Limited returns the event with every text cut to the length that this package itself produces.
func (e Event) Limited() Event {
	e.Site, e.Request, e.Client, e.Host = clip(e.Site, 64), clip(e.Request, 64), clip(e.Client, 64), clip(e.Host, 255)
	e.Trial = clip(e.Trial, 64)
	e.Method, e.Path = clip(e.Method, 20), clip(e.Path, maxPath)
	e.Rules = append([]Rule{}, e.Rules[:min(len(e.Rules), maxRules)]...)
	for i, r := range e.Rules {
		e.Rules[i] = Rule{ID: r.ID, Message: clip(r.Message, maxValue), Severity: clip(r.Severity, 20), Target: clip(r.Target, maxValue), Value: clip(r.Value, maxValue)}
	}
	return e
}

// clip shortens s and removes what a terminal or a log viewer might act on.
func clip(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f || r == utf8.RuneError {
			return '·'
		}
		return r
	}, s[:min(len(s), 4*limit)])
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}
