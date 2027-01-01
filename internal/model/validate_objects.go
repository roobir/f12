package model

// Per-object validation rules, called from Config.Validate.

import (
	"crypto/x509"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var headerRE = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")

var methodRE = regexp.MustCompile("^[A-Z]{1,20}$")

// managedHeaders are set by F12 for every request; rules must not override them.
var managedHeaders = []string{"host", "x-forwarded-for", "x-forwarded-proto", "x-forwarded-host"}

func (r Rule) validate(k checker, field string, pools map[string]bool) {
	k.check(slices.Contains([]string{"prefix", "exact", "regex"}, r.PathKind), field, "rule %q: choose how the path is matched", r.Name)
	k.check(r.PathKind == "regex" || strings.HasPrefix(r.Path, "/"), field, "rule %q: the path must start with /", r.Name)
	k.check(r.PathKind != "regex" || compiles(r.Path), field, "rule %q: the path expression is not valid", r.Name)
	k.check(r.Method == "" || methodRE.MatchString(strings.ToUpper(r.Method)), field, "rule %q: the method must be one word, such as GET", r.Name)
	k.check(r.HeaderName == "" || headerRE.MatchString(r.HeaderName), field, "rule %q: invalid header name", r.Name)
	checkCIDRs(k, field, r.AllowFrom)
	r.Limit.validate(k, field, fmt.Sprintf("rule %q: ", r.Name))
	k.check(r.Limit == nil || r.Action == "pool", field, "rule %q: only requests that go to a pool can have their own limit", r.Name)
	switch r.Action {
	case "pool":
		k.check(pools[r.PoolID], field, "rule %q: choose a pool", r.Name)
		k.check(r.CanaryPoolID == "" || pools[r.CanaryPoolID], field, "rule %q: the canary pool no longer exists", r.Name)
		k.check(r.PathRewrite == "" || r.PathKind == "regex" || (strings.HasPrefix(r.PathRewrite, "/") && !strings.ContainsAny(r.PathRewrite, "?#\r\n\x00")),
			field, "rule %q: the new path must start with / and cannot have a query", r.Name)
		k.check(r.CanaryPercent >= 0 && r.CanaryPercent <= 100, field, "rule %q: canary share must be 0-100", r.Name)
	case "redirect":
		k.check(strings.HasPrefix(r.RedirectTo, "/") || strings.HasPrefix(r.RedirectTo, "https://") || strings.HasPrefix(r.RedirectTo, "http://"),
			field, "rule %q: redirect to a path or a full URL", r.Name)
	case "deny":
	default:
		k.bad(field, "rule %q: choose an action", r.Name)
	}
	for name, v := range r.SetHeaders {
		k.check(headerRE.MatchString(name) && !strings.ContainsAny(v, "\r\n\x00"), field, "rule %q: invalid header %q", r.Name, name)
		k.check(!slices.Contains(managedHeaders, strings.ToLower(name)), field, "rule %q: F12 manages the %s header", r.Name, name)
	}
	for _, name := range r.RemoveHeaders {
		k.check(headerRE.MatchString(name) && !strings.EqualFold(name, "host"), field, "rule %q: cannot remove header %q", r.Name, name)
	}
}

func (p Pool) validate(k checker) {
	k.check(slices.Contains([]string{"round_robin", "least_request", "ring_hash", "maglev", "random"}, p.Algorithm), "algorithm", "choose a load-balancing method")
	k.check(len(p.Members) > 0, "members", "add at least one member")
	primary, seen := 0, map[string]bool{}
	for _, m := range p.Members {
		_, ipErr := netip.ParseAddr(m.Address)
		k.check(ipErr == nil || (ValidHost(strings.ToLower(m.Address)) && !strings.HasPrefix(m.Address, "*")), "members", "%q is not an IP address or hostname", m.Address)
		k.check(m.Port > 0 && m.Port < 65536, "members", "%s: port must be 1-65535", m.Address)
		k.check(m.Weight >= 0 && m.Weight <= 128, "members", "%s: weight must be 1-128", m.Address)
		k.check(m.Group >= 0 && m.Group <= 16, "members", "%s: priority group must be 0-16", m.Address)
		k.check(slices.Contains([]string{MemberEnabled, MemberDrain, MemberOffline}, m.State), "members", "%s: unknown state %q", m.Address, m.State)
		key := strings.ToLower(m.Address) + ":" + strconv.Itoa(m.Port)
		k.check(!seen[key], "members", "%s is listed twice", key)
		seen[key] = true
		if m.Group == 0 {
			primary++
		}
	}
	k.check(len(p.Members) == 0 || primary > 0, "members", "group 0 needs at least one member")
	k.check(p.MinActive >= 0 && p.MinActive <= primary, "minActive", "minimum active members cannot exceed the %d in group 0", primary)
	k.check(!p.Persistence.Encrypted || p.Persistence.Kind == "cookie", "persistence", "only a cookie can be encrypted")
	switch p.Persistence.Kind {
	case "":
	case "cookie":
		k.check(headerRE.MatchString(p.Persistence.CookieName), "persistence", "enter a valid cookie name")
		k.check(slices.Contains([]string{"", "Lax", "Strict", "None"}, p.Persistence.SameSite), "persistence", "unknown SameSite value")
	case "source", "header":
		k.check(p.Algorithm == "ring_hash" || p.Algorithm == "maglev", "persistence", "source and header persistence need Ring hash or Maglev")
		k.check(p.Persistence.Kind == "source" || headerRE.MatchString(p.Persistence.Header), "persistence", "enter a valid header name")
	default:
		k.bad("persistence", "unknown persistence %q", p.Persistence.Kind)
	}
	k.check(p.UpstreamTLS.SNI == "" || ValidHost(p.UpstreamTLS.SNI), "upstreamTls", "the server name is not a valid hostname")
	k.check(p.UpstreamTLS.CAPEM == "" || x509.NewCertPool().AppendCertsFromPEM([]byte(p.UpstreamTLS.CAPEM)), "upstreamTls", "the CA bundle has no PEM certificate")
	k.check(min(p.Limits.MaxConnections, p.Limits.MaxPending, p.Limits.MaxRetries, p.Limits.ConnectTimeoutS) >= 0, "limits", "limits cannot be negative")
	k.check(p.Outlier.MaxEjectPerc >= 0 && p.Outlier.MaxEjectPerc <= 100, "outlier", "maximum ejected share must be 0-100")
}

func (m Monitor) validate(k checker) {
	k.check(slices.Contains([]string{"http", "tcp", "grpc"}, m.Kind), "kind", "choose a monitor type")
	k.check(m.Interval > 0 && m.Timeout > 0, "intervalSecs", "interval and timeout must be at least 1 second")
	k.check(m.Rise > 0 && m.Fall > 0, "rise", "rise and fall must be at least 1")
	if m.Kind == "http" {
		k.check(strings.HasPrefix(m.Path, "/"), "path", "the path must start with /")
		_, err := ParseStatuses(m.Statuses)
		k.check(err == nil, "statuses", "%v", err)
	}
}

func (r RewriteProfile) validate(k checker) {
	expr, _ := r.Pattern()
	k.check(r.Match != "" && r.To != "", "match", "enter both the client hostname and the backend hostname")
	if r.Regex {
		k.check(compiles(expr), "match", "the expression is not valid")
		return
	}
	k.check(ValidHost(r.Match) && ValidHost(r.To), "match", "use hostnames, or switch on regular expressions")
	k.check(strings.HasPrefix(r.Match, "*.") == strings.HasPrefix(r.To, "*."), "to", "use *. on both sides or on neither")
}

func (t TLSProfile) validate(k checker) {
	k.check(t.MinVersion == "1.2" || t.MinVersion == "1.3", "minVersion", "choose TLS 1.2 or 1.3")
	k.check(t.HSTSSecs >= 0, "hstsSecs", "HSTS duration cannot be negative")
	k.check(t.ClientCAPEM == "" || x509.NewCertPool().AppendCertsFromPEM([]byte(t.ClientCAPEM)), "clientCaPem", "the client CA has no PEM certificate")
}
