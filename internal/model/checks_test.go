package model

import "testing"

func TestCheckHost(t *testing.T) {
	pool := Pool{ID: "p", Members: []Member{{Address: "192.0.2.1", Port: 80}}}
	site := func(change func(*Site)) *Config {
		s := Site{Enabled: true, Kind: KindHTTP, PoolID: "p", Hostnames: []string{"*.example.com", "app.example.com"}}
		change(&s)
		return &Config{Sites: []Site{s}, Rewrites: []RewriteProfile{{ID: "r", Match: "*.example.com", To: "*.internal"}}}
	}
	for name, c := range map[string]struct {
		config *Config
		want   string
	}{
		"the name of the site":   {site(func(*Site) {}), "app.example.com"},
		"after a rewrite":        {site(func(s *Site) { s.RewriteID = "r" }), "app.internal"},
		"only for a path":        {site(func(s *Site) { s.PoolID, s.Rules = "x", []Rule{{PoolID: "p"}} }), "app.example.com"},
		"only a wildcard":        {site(func(s *Site) { s.Hostnames = s.Hostnames[:1] }), "192.0.2.1"},
		"a site that is off":     {site(func(s *Site) { s.Enabled = false }), "192.0.2.1"},
		"a site with other pool": {site(func(s *Site) { s.PoolID = "x" }), "192.0.2.1"},
	} {
		if got := c.config.CheckHost(pool); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	pool.Members[0].Address = "2001:db8::1"
	if got := (&Config{}).CheckHost(pool); got != "[2001:db8::1]:80" {
		t.Errorf("IPv6: %q", got)
	}
}

func TestAccepts(t *testing.T) {
	for _, c := range []struct {
		statuses string
		status   int
		want     bool
	}{{"", 200, true}, {"", 204, false}, {"200-299,401", 401, true}, {"200-299,401", 400, false}} {
		if got := (Monitor{Statuses: c.statuses}).Accepts(c.status); got != c.want {
			t.Errorf("%q accepts %d: %v", c.statuses, c.status, got)
		}
	}
}

func TestCheckName(t *testing.T) {
	pool := Pool{Members: []Member{{Address: "192.0.2.1"}}}
	for _, c := range []struct{ pool, check, want string }{
		{"a.test", "b.test", "a.test"}, {"", "b.test:8443", "b.test"}, {"", "192.0.2.9", ""}, {"", "", ""},
	} {
		pool.UpstreamTLS.SNI = c.pool
		if got := (&Config{}).CheckName(Monitor{Host: c.check}, pool); got != c.want {
			t.Errorf("%q and %q: %q, want %q", c.pool, c.check, got, c.want)
		}
	}
}
