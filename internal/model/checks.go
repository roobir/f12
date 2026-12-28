package model

// What health checks ask for and accept.

import (
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// anyHTTP is what Envoy accepts when a check names no status codes.
const anyHTTP = "200"

// Expected is the list of accepted status codes in words.
func (m Monitor) Expected() string {
	if m.Statuses == "" {
		return anyHTTP
	}
	return m.Statuses
}

// Accepts reports whether a status code counts as working.
func (m Monitor) Accepts(status int) bool {
	ranges, err := ParseStatuses(m.Expected())
	return err == nil && slices.ContainsFunc(ranges, func(r StatusRange) bool { return r.From <= status && status <= r.To })
}

// CheckHost is the name that a pool's app knows itself by: the one that the first site with this pool passes on.
// Without a site that has a plain name, it is the address of the first server.
func (c *Config) CheckHost(p Pool) string {
	for _, s := range c.Sites {
		if s.Kind != KindHTTP || !s.Enabled || !slices.Contains(s.Pools(), p.ID) {
			continue
		}
		for _, h := range s.Hostnames {
			if strings.HasPrefix(h, "*.") {
				continue
			}
			for _, r := range c.Rewrites {
				if r.ID == s.RewriteID {
					return r.Apply(h)
				}
			}
			return h
		}
	}
	if len(p.Members) == 0 {
		return ""
	}
	if m := p.Members[0]; strings.Contains(m.Address, ":") { // IPv6
		return net.JoinHostPort(m.Address, strconv.Itoa(m.Port))
	}
	return p.Members[0].Address
}

// CheckName is the name for TLS when no visitor asks: the one of the pool, of the check, or of the site.
func (c *Config) CheckName(m Monitor, p Pool) string {
	for _, name := range []string{p.UpstreamTLS.SNI, m.Host, c.CheckHost(p)} {
		if name == "" {
			continue
		}
		if host, _, err := net.SplitHostPort(name); err == nil {
			name = host
		}
		if _, err := netip.ParseAddr(name); err == nil {
			return "" // TLS knows no addresses here
		}
		return name
	}
	return ""
}

// Validate checks a monitor on its own.
func (m Monitor) Validate() (out Problems) {
	m.validate(checker{"monitors", m.ID, m.Name, &out})
	return out
}
