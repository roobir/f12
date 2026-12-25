package model

// Which sites, pools and certificates belong to which group.

import (
	"strings"
	"testing"
)

func grouped() *Config {
	pool := func(id, monitor string) Pool {
		return Pool{ID: id, Name: id, Algorithm: "round_robin", MonitorID: monitor, Members: []Member{{Address: "192.0.2.1", Port: 80, Weight: 1, State: MemberEnabled}}}
	}
	site := func(id, host, pool string, groups ...string) Site {
		return Site{ID: id, Name: id, Enabled: true, Kind: KindHTTP, Hostnames: []string{host}, PoolID: pool, Groups: groups}
	}
	c := &Config{Pools: []Pool{pool("inner", ""), pool("edge", ""), pool("canary", ""), pool("spare", "")},
		Rewrites: []RewriteProfile{{ID: "rw", Name: "rw", Match: "a.test", To: "b.test"}},
		Sites:    []Site{site("internal", "wiki.home.test", "inner"), site("public", "shop.test", "edge", "dmz")}}
	c.Sites[0].RewriteID = "rw"
	c.Sites[1].Rules = []Rule{{Name: "r", PathKind: "prefix", Path: "/", Action: "pool", PoolID: "edge", CanaryPoolID: "canary", CanaryPercent: 5}}
	return c
}

func ids(c *Config) string {
	out := []string{}
	for _, s := range c.Sites {
		out = append(out, s.ID)
	}
	for _, p := range c.Pools {
		out = append(out, p.ID)
	}
	for _, r := range c.Rewrites {
		out = append(out, r.ID)
	}
	return strings.Join(out, " ")
}

func TestAGroupOnlySeesItsOwn(t *testing.T) {
	c := grouped()
	for group, want := range map[string]string{DefaultGroup: "internal inner spare rw", "dmz": "public edge canary", "other": ""} {
		if got := ids(c.For(group)); got != want {
			t.Errorf("%s sees %q, want %q", group, got, want)
		}
	}
	for _, x := range []struct {
		group, name string
		want        bool
	}{{"dmz", "shop.test", true}, {"dmz", "*.home.test", false}, {"dmz", "unused.test", false}, {DefaultGroup, "*.home.test", true}, {DefaultGroup, "shop.test", false}, {DefaultGroup, "unused.test", true}} {
		if got := c.NeedsCertificate(x.group, []string{x.name}); got != x.want {
			t.Errorf("%s gets the certificate for %s: %v", x.group, x.name, got)
		}
	}
}

func TestOneHostnameInTwoGroups(t *testing.T) {
	c := grouped()
	c.Sites[0].Hostnames = []string{"shop.test"}
	if err := c.Validate(); err != nil {
		t.Errorf("inside and outside may serve the same name: %v", err)
	}
	c.Sites[0].Groups = []string{DefaultGroup, "dmz"}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "already used") {
		t.Errorf("the same name twice in one group: %v", err)
	}
	c.Sites[0].Groups = []string{"No Good"}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "group name") {
		t.Errorf("a bad group name: %v", err)
	}
}
