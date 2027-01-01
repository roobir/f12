package model

import (
	"errors"
	"strings"
	"testing"
)

func TestCertCovers(t *testing.T) {
	for _, c := range []struct {
		san, host string
		want      bool
	}{
		{"*.home.test", "app.home.test", true}, {"*.home.test", "APP.home.test", true}, {"*.home.test", "a.b.home.test", false},
		{"*.home.test", "home.test", false}, {"home.test", "home.test", true}, {"*.home.test", "*.home.test", true}, {"*.home.test", "*.a.home.test", false},
	} {
		if got := CertCovers(c.san, c.host); got != c.want {
			t.Errorf("CertCovers(%q, %q) = %v", c.san, c.host, got)
		}
	}
}

func TestRewriteApply(t *testing.T) {
	for _, c := range []struct {
		r          RewriteProfile
		host, want string
	}{
		{RewriteProfile{Match: "*.home.test", To: "*.cloud.home.test"}, "app.home.test", "app.cloud.home.test"},
		{RewriteProfile{Match: "a.test", To: "b.test"}, "a.test", "b.test"},
		{RewriteProfile{Match: "a.test", To: "b.test"}, "axtest", "axtest"}, // the dot is literal
		{RewriteProfile{Match: `^(\w+)\.(\w+)\.test$`, To: "$2-$1.test", Regex: true}, "x.y.test", "y-x.test"},
	} {
		if got := c.r.Apply(c.host); got != c.want {
			t.Errorf("%+v on %s: %s", c.r, c.host, got)
		}
	}
}

func valid() *Config {
	return &Config{
		Pools: []Pool{{ID: "p", Name: "web", Algorithm: "round_robin", Members: []Member{{Address: "app", Port: 80, Weight: 1, State: MemberEnabled}}}},
		Sites: []Site{{ID: "s", Name: "git", Enabled: true, Kind: KindHTTP, Hostnames: []string{"git.test"}, PoolID: "p"}},
	}
}

func TestValidate(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatalf("a normal configuration: %v", err)
	}
	sealed := valid()
	sealed.Pools[0].Persistence = Persistence{Kind: "cookie", CookieName: "stay", Encrypted: true}
	if err := sealed.Validate(); err != nil {
		t.Fatalf("an encrypted cookie: %v", err)
	}
	for field, breakIt := range map[string]func(*Config){
		"persistence":    func(c *Config) { c.Pools[0].Persistence = Persistence{Encrypted: true} },
		"poolId":         func(c *Config) { c.Sites[0].PoolID = "gone" },
		"hostnames":      func(c *Config) { c.Sites = append(c.Sites, c.Sites[0]) },
		"kind":           func(c *Config) { c.Sites[0].Kind = "ftp" },
		"allowFrom":      func(c *Config) { c.Sites[0].AllowFrom = []string{"10.0.0.1"} },
		"port":           func(c *Config) { c.Sites[0].Kind, c.Sites[0].Port = KindTCP, 8443 },
		"trustedProxies": func(c *Config) { c.Settings.TrustedProxies = []string{"everyone"} },
		"rules.0": func(c *Config) {
			c.Sites[0].Rules = []Rule{{Name: "api", PathKind: "prefix", Path: "/api", Action: "pool", PoolID: "p", PathRewrite: "v1"}}
		},
		"monitorId": func(c *Config) { c.Pools[0].MonitorID = "gone" },
	} {
		c := valid()
		breakIt(c)
		var problems Problems
		errors.As(c.Validate(), &problems)
		found := false
		for _, p := range problems {
			found = found || p.Field == field
		}
		if !found {
			t.Errorf("a bad %s gave %+v", field, problems)
		}
	}
}

func FuzzValidHost(f *testing.F) {
	for _, s := range []string{"a.test", "*.a.test", "-a.test", "a..test", "A.test", "a.test\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if ValidHost(s) && (s != strings.ToLower(s) || strings.ContainsAny(s, " /\\\n\r\t\"'<>%")) {
			t.Errorf("%q is not a hostname", s)
		}
	})
}
