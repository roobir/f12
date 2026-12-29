package model

// Validation of a whole configuration. Every problem is reported, each naming the object and
// field, so the GUI can show them together instead of one per attempt.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Problem is one validation failure.
type Problem struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Problems is an error carrying every failure found.
type Problems []Problem

func (p Problems) Error() string {
	lines := make([]string, len(p))
	for i, x := range p {
		lines[i] = x.Message
	}
	return strings.Join(lines, "; ")
}

type checker struct {
	kind, id, name string
	out            *Problems
}

func (c checker) bad(field, format string, args ...any) {
	*c.out = append(*c.out, Problem{c.kind, c.id, field, c.name + ": " + fmt.Sprintf(format, args...)})
}

func (c checker) check(ok bool, field, format string, args ...any) {
	if !ok {
		c.bad(field, format, args...)
	}
}

// ReservedPorts are the container ports F12 itself listens on.
var ReservedPorts = []int{8080, 8443, 8181, 8182, 8183}

// Validate returns nil or a Problems error.
func (c *Config) Validate() error {
	var out Problems
	pools, monitors, rewrites, tls := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, m := range c.Monitors {
		monitors[m.ID] = true
		m.validate(checker{"monitors", m.ID, m.Name, &out})
	}
	for _, p := range c.Pools {
		pools[p.ID] = true
		k := checker{"pools", p.ID, p.Name, &out}
		k.check(p.MonitorID == "" || monitors[p.MonitorID], "monitorId", "the health monitor no longer exists")
		p.validate(k)
	}
	for _, r := range c.Rewrites {
		rewrites[r.ID] = true
		r.validate(checker{"rewrites", r.ID, r.Name, &out})
	}
	for _, t := range c.TLS {
		tls[t.ID] = true
		t.validate(checker{"tls", t.ID, t.Name, &out})
	}
	profiles := map[string]bool{}
	for _, w := range c.WAF {
		profiles[w.ID] = true
		w.validate(checker{"waf", w.ID, w.Name, &out})
	}
	apps := map[string]bool{}
	for _, a := range BuiltInApps() {
		apps[a.ID] = true
	}
	for _, a := range c.Apps {
		apps[a.ID] = true
		a.validate(checker{"apps", a.ID, a.Name, &out})
	}
	endpoints := map[string]bool{}
	for _, l := range c.Endpoints {
		endpoints[l.ID] = true
		l.validate(checker{"endpoints", l.ID, l.Name, &out})
	}
	scripts := map[string]bool{}
	for _, s := range c.Scripts {
		scripts[s.ID] = true
		s.validate(checker{"scripts", s.ID, s.Name, &out})
	}
	providers := map[string]bool{}
	for _, p := range c.Identity {
		providers[p.ID] = true
		p.validate(checker{"identity", p.ID, p.Name, &out})
	}
	hosts, ports := taken{}, taken{}
	for _, s := range c.Sites {
		k := checker{"sites", s.ID, s.Name, &out}
		k.check(pools[s.PoolID], "poolId", "choose a pool")
		k.check(s.RewriteID == "" || rewrites[s.RewriteID], "rewriteId", "the rewrite profile no longer exists")
		k.check(s.TLSID == "" || tls[s.TLSID], "tlsId", "the TLS profile no longer exists")
		s.WAF.validate(k, s.Kind, profiles, apps, endpoints)
		s.SignIn.validate(k, s.Kind, providers)
		s.validateScripts(k, scripts)
		s.validate(k, pools, hosts, ports)
	}
	k := checker{"settings", "settings", "Settings", &out}
	k.check(c.Settings.PublicHTTPSPort >= 0 && c.Settings.PublicHTTPSPort < 65536, "publicHttpsPort", "port must be 1-65535")
	k.check(c.Settings.TryForSecs >= 0 && c.Settings.TryForSecs <= 60, "tryForSecs", "choose 0-60 seconds")
	checkCIDRs(k, "trustedProxies", c.Settings.TrustedProxies)
	c.Settings.CrowdSec.validate(k)
	c.Settings.Patches.validate(k)
	if len(out) > 0 {
		return out
	}
	return nil
}

func (s Site) validate(k checker, pools map[string]bool, hosts, ports taken) {
	k.check(slices.Contains([]string{KindHTTP, KindTCP, KindPassthrough}, s.Kind), "kind", "unknown site type %q", s.Kind)
	k.check(s.IdleSecs >= 0, "idleSecs", "idle timeout cannot be negative")
	checkCIDRs(k, "allowFrom", s.AllowFrom)
	s.Limit.validate(k, "limit", "")
	k.check(s.Limit == nil || s.Kind == KindHTTP, "limit", "a request limit needs a site that F12 decrypts")
	for _, g := range s.Groups {
		k.check(ValidGroup(g), "groups", "%q is not a valid group name", g)
	}
	if s.Kind == KindTCP {
		k.check(s.Port >= 1024 && s.Port < 65536, "port", "use a port between 1024 and 65535; map lower ports in Docker")
		k.check(!slices.Contains(ReservedPorts, s.Port), "port", "port %d is used by F12 itself", s.Port)
		if other, dup := ports.claim(strconv.Itoa(s.Port), s); dup {
			k.bad("port", "port %d is already used by %s", s.Port, other)
		}
		return
	}
	k.check(len(s.Hostnames) > 0, "hostnames", "add at least one hostname")
	for _, h := range s.Hostnames {
		k.check(ValidHost(h), "hostnames", "%q is not a valid hostname", h)
		if other, dup := hosts.claim(h, s); dup {
			k.bad("hostnames", "%s is already used by %s", h, other)
		}
	}
	for i, r := range s.Rules {
		r.validate(k, fmt.Sprintf("rules.%d", i), pools)
	}
}
