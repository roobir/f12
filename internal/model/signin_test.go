package model

import (
	"strings"
	"testing"
)

func withSignIn(change func(*Config)) *Config {
	c := &Config{Settings: Settings{PublicHTTPSPort: 443},
		Pools: []Pool{{ID: "p", Name: "p", Algorithm: "round_robin", Members: []Member{{Address: "192.0.2.1", Port: 80, Weight: 1, State: MemberEnabled}}}},
		Identity: []IdentityProvider{{ID: "idp", Name: "Radish", Issuer: "https://id.test", ClientID: "f12", AuthorizationURL: "https://id.test/a",
			TokenURL: "https://id.test:8443/t", KeysURL: "https://keys.test/k", Scopes: []string{"groups"}, Groups: "groups"}, {ID: "unused"}},
		Sites: []Site{{ID: "s", Name: "s", Enabled: true, Kind: KindHTTP, Hostnames: []string{"a.test"}, PoolID: "p", SignIn: &SignIn{ProviderID: "idp"}}}}
	c.Identity = c.Identity[:1]
	change(c)
	return c
}

func TestSignInSettings(t *testing.T) {
	if err := withSignIn(func(*Config) {}).Validate(); err != nil {
		t.Fatal(err)
	}
	for want, change := range map[string]func(*Config){
		"token address":       func(c *Config) { c.Identity[0].TokenURL = "http://id.test/t" },
		"sign-in address":     func(c *Config) { c.Identity[0].AuthorizationURL = "" },
		"address of the keys": func(c *Config) { c.Identity[0].KeysURL = "https://user@id.test/" },
		"sign-out address":    func(c *Config) { c.Identity[0].LogoutURL = "javascript:alert(1)" },
		"client ID":           func(c *Config) { c.Identity[0].ClientID = "a b" },
		"valid scope":         func(c *Config) { c.Identity[0].Scopes = []string{"a b"} },
		"PEM":                 func(c *Config) { c.Identity[0].CAPEM = "x" },
		"choose where":        func(c *Config) { c.Identity = nil },
		"needs a name":        func(c *Config) { c.Sites[0].SignIn.Groups = []string{""} },
		"decrypts":            func(c *Config) { c.Sites[0].Kind = KindPassthrough },
	} {
		if err := withSignIn(change).Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestProvidersAreBackendsWhereTheyAreUsed(t *testing.T) {
	c := withSignIn(func(*Config) {})
	got := c.For(DefaultGroup).Backends()
	if len(got) != 3 || got[1].Members[0].Address != "id.test" || got[1].Members[0].Port != 8443 || got[2].Members[0].Address != "keys.test" || got[2].Members[0].Port != 443 {
		t.Errorf("%+v", got)
	}
	for _, p := range got[1:] {
		if !p.UpstreamTLS.Enabled || !p.UpstreamTLS.Verify {
			t.Errorf("%s is not verified", p.ID)
		}
	}
	if other := c.For("elsewhere"); len(other.Identity) != 0 || len(other.Backends()) != 0 {
		t.Errorf("another group got %+v", other)
	}
}
