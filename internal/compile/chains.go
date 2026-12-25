package compile

// Groups sites by TLS profile. Each group gets its own filter chain and route table, so a
// browser reusing a connection cannot reach a site with stricter TLS rules (it gets a 421).

import (
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

type group struct {
	name    string // route table name
	profile model.TLSProfile
	sites   []model.Site
	names   []string // SNI names; empty means "everything else"
}

func (c *compiler) httpSites() (out []model.Site) {
	for _, s := range c.Config.Sites {
		if s.Enabled && s.Kind == model.KindHTTP {
			out = append(out, s)
		}
	}
	return out
}

// groups returns the default group first, then one per TLS profile in use.
func (c *compiler) groups() []group {
	base := group{name: "https", profile: model.TLSProfile{MinVersion: "1.2"}}
	byProfile := map[string]*group{}
	order := []string{}
	for _, s := range c.httpSites() {
		if s.TLSID == "" {
			base.sites = append(base.sites, s)
			continue
		}
		g := byProfile[s.TLSID]
		if g == nil {
			g = &group{name: "https-" + s.TLSID, profile: c.tls[s.TLSID]}
			byProfile[s.TLSID] = g
			order = append(order, s.TLSID)
		}
		g.sites = append(g.sites, s)
		g.names = append(g.names, s.Hostnames...)
	}
	slices.Sort(order)
	out := []group{base}
	for _, id := range order {
		slices.Sort(byProfile[id].names)
		out = append(out, *byProfile[id])
	}
	return out
}

// overlapped lists default-group hostnames that another chain's wildcard would capture by SNI.
// They need an explicit match to stay in the default group.
func (c *compiler) overlapped(groups []group) (out []string) {
	wildcards := []string{}
	for _, g := range groups[1:] {
		wildcards = append(wildcards, g.names...)
	}
	for _, s := range c.Config.Sites {
		if s.Enabled && s.Kind == model.KindPassthrough {
			wildcards = append(wildcards, s.Hostnames...)
		}
	}
	for _, s := range groups[0].sites {
		for _, h := range s.Hostnames {
			if slices.ContainsFunc(wildcards, func(w string) bool {
				return strings.HasPrefix(w, "*.") && strings.HasSuffix(h, w[1:])
			}) {
				out = append(out, h)
			}
		}
	}
	slices.Sort(out)
	return out
}

// foreign lists the hostnames served by the other groups.
func foreign(groups []group, self string) (out []string) {
	for _, g := range groups {
		if g.name == self {
			continue
		}
		for _, s := range g.sites {
			out = append(out, s.Hostnames...)
		}
	}
	slices.Sort(out)
	return out
}
