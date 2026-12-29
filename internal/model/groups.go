package model

// Host groups: which hosts serve a site. A host only ever receives what its own group needs, so
// taking over a host at the edge does not reveal the internal sites.

import (
	"regexp"
	"slices"
)

// DefaultGroup is where hosts and sites belong unless someone chooses otherwise.
const DefaultGroup = "default"

var groupRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// ValidGroup reports whether g can name a host group.
func ValidGroup(g string) bool { return groupRE.MatchString(g) }

// HostGroups returns the groups that serve a site.
func (s Site) HostGroups() []string {
	if len(s.Groups) == 0 {
		return []string{DefaultGroup}
	}
	return s.Groups
}

// ServedBy reports whether hosts of a group serve the site.
func (s Site) ServedBy(group string) bool { return slices.Contains(s.HostGroups(), group) }

// Pools lists every pool a site can send requests to. Some may be empty.
func (s Site) Pools() []string {
	out := []string{s.PoolID}
	for _, r := range s.Rules {
		out = append(out, r.PoolID, r.CanaryPoolID)
	}
	return out
}

// For returns the part of the configuration that a group needs. Whatever no site uses yet belongs
// to the default group, where its health is visible before the first site points to it.
func (c *Config) For(group string) *Config {
	out := &Config{Settings: c.Settings}
	used, wanted := map[string]bool{}, map[string]bool{} // by any site, by a site of this group
	for _, s := range c.Sites {
		served := s.ServedBy(group)
		if served {
			out.Sites = append(out.Sites, s)
		}
		if served && s.SignIn != nil {
			wanted[s.SignIn.ProviderID] = true
		}
		for _, id := range slices.Concat(s.Pools(), s.ScriptIDs, []string{s.RewriteID, s.TLSID, s.WAF.ProfileID, s.WAF.App, s.WAF.EndpointsID}) {
			used[id] = true
			wanted[id] = wanted[id] || served
		}
	}
	needs := func(id string) bool { return wanted[id] || (group == DefaultGroup && !used[id]) }
	for _, p := range c.Pools {
		if needs(p.ID) {
			out.Pools = append(out.Pools, p)
			wanted[p.MonitorID] = true
		}
	}
	for _, m := range c.Monitors {
		if wanted[m.ID] {
			out.Monitors = append(out.Monitors, m)
		}
	}
	for _, r := range c.Rewrites {
		if needs(r.ID) {
			out.Rewrites = append(out.Rewrites, r)
		}
	}
	for _, t := range c.TLS {
		if needs(t.ID) {
			out.TLS = append(out.TLS, t)
		}
	}
	for _, w := range c.WAF {
		if needs(w.ID) {
			out.WAF = append(out.WAF, w)
		}
	}
	for _, a := range c.Apps {
		if wanted[a.ID] {
			out.Apps = append(out.Apps, a)
		}
	}
	for _, l := range c.Endpoints {
		if wanted[l.ID] {
			out.Endpoints = append(out.Endpoints, l)
		}
	}
	for _, s := range c.Scripts {
		if wanted[s.ID] { // one that no site uses may be half written
			out.Scripts = append(out.Scripts, s)
		}
	}
	for _, p := range c.Identity {
		if wanted[p.ID] {
			out.Identity = append(out.Identity, p)
		}
	}
	return out
}

// NeedsCertificate reports whether hosts of a group need a certificate with these names. One that
// fits no site at all belongs to the default group.
func (c *Config) NeedsCertificate(group string, names []string) bool {
	used := false
	for _, s := range c.Sites {
		covers := slices.ContainsFunc(s.Hostnames, func(h string) bool {
			return s.Kind == KindHTTP && slices.ContainsFunc(names, func(san string) bool { return CertCovers(san, h) })
		})
		if covers && s.ServedBy(group) {
			return true
		}
		used = used || covers
	}
	return !used && group == DefaultGroup
}
