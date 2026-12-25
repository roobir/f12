package model

// Hostname rules shared by validation, certificate matching and the rewrite compiler.

import (
	"regexp"
	"strings"
)

var hostRE = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)*[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// ValidHost reports whether h is a lower-case hostname, optionally with a leading "*." label.
func ValidHost(h string) bool { return len(h) <= 253 && hostRE.MatchString(h) }

// CertCovers reports whether a certificate name covers a site hostname. As in X.509, a
// wildcard stands for exactly one label: *.example.com does not cover a.b.example.com.
func CertCovers(san, host string) bool {
	san, host = strings.ToLower(san), strings.ToLower(host)
	if san == host {
		return true
	}
	suffix, ok := strings.CutPrefix(san, "*.")
	if !ok || strings.HasPrefix(host, "*.") {
		return false
	}
	_, parent, found := strings.Cut(host, ".")
	return found && parent == suffix
}

// Pattern returns the RE2 expression and \1-style substitution that turn the client's host
// into the backend's host.
func (r RewriteProfile) Pattern() (expr, sub string) {
	if r.Regex {
		return r.Match, dollarRE.ReplaceAllString(strings.ReplaceAll(r.To, `\`, `\\`), `\$1`)
	}
	if suffix, ok := strings.CutPrefix(r.Match, "*."); ok {
		return `^(.*)\.` + regexp.QuoteMeta(suffix) + `$`, `\1.` + strings.TrimPrefix(r.To, "*.")
	}
	return `^` + regexp.QuoteMeta(r.Match) + `$`, r.To
}

var dollarRE = regexp.MustCompile(`\$([0-9])`)

// Apply returns the backend host for a client host; unmatched hosts are unchanged.
func (r RewriteProfile) Apply(host string) string {
	expr, sub := r.Pattern()
	re, err := regexp.Compile(expr)
	if err != nil {
		return host
	}
	return re.ReplaceAllString(host, backslashRE.ReplaceAllString(sub, `$${$1}`))
}

var backslashRE = regexp.MustCompile(`\\([0-9])`)
