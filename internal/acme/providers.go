package acme

// The DNS services that can prove ownership of a domain.

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/cloudflare"
	"github.com/go-acme/lego/v5/providers/dns/desec"
	"github.com/go-acme/lego/v5/providers/dns/digitalocean"
	"github.com/go-acme/lego/v5/providers/dns/dnsupdate"
	"github.com/go-acme/lego/v5/providers/dns/httpreq"
)

// Field describes one provider setting for the GUI.
type Field struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Secret bool   `json:"secret"`
}

// Provider is a DNS service F12 can create TXT records with.
type Provider struct {
	ID     string  `json:"id"`
	Label  string  `json:"label"`
	Help   string  `json:"help"`
	Fields []Field `json:"fields"`
	make   func(f map[string]string) (challenge.Provider, error)
}

// Providers lists the supported DNS services, Cloudflare first.
var Providers = []Provider{
	{ID: "cloudflare", Label: "Cloudflare", Help: "Create an API token with Zone:DNS:Edit for the zones you need.",
		Fields: []Field{{"token", "API token", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := cloudflare.NewDefaultConfig()
			c.AuthToken = f["token"]
			return cloudflare.NewDNSProviderConfig(c)
		}},
	{ID: "desec", Label: "deSEC", Fields: []Field{{"token", "API token", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := desec.NewDefaultConfig()
			c.Token = f["token"]
			return desec.NewDNSProviderConfig(c)
		}},
	{ID: "digitalocean", Label: "DigitalOcean", Fields: []Field{{"token", "API token", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := digitalocean.NewDefaultConfig()
			c.AuthToken = f["token"]
			return digitalocean.NewDNSProviderConfig(c)
		}},
	{ID: "rfc2136", Label: "RFC 2136 (BIND, Windows DNS, PowerDNS)",
		Fields: []Field{{"nameserver", "Name server (host:port)", false}, {"algorithm", "TSIG algorithm, e.g. hmac-sha256.", false},
			{"key", "TSIG key name", false}, {"secret", "TSIG secret", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := dnsupdate.NewDefaultConfig()
			c.Nameserver, c.TSIGAlgorithm, c.TSIGKey, c.TSIGSecret = f["nameserver"], f["algorithm"], f["key"], f["secret"]
			return dnsupdate.NewDNSProviderConfig(c)
		}},
	{ID: "webhook", Label: "Webhook", Help: "F12 posts {fqdn, value} to /present and /cleanup under this address.",
		Fields: []Field{{"url", "Address", false}, {"username", "User name", false}, {"password", "Password", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			u, err := url.Parse(f["url"])
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				return nil, errors.New("the webhook address must be a full http(s) URL")
			}
			c := httpreq.NewDefaultConfig()
			c.Endpoint, c.Username, c.Password = u, f["username"], f["password"]
			return httpreq.NewDNSProviderConfig(c)
		}},
}

func makeProvider(id string, fields map[string]string) (challenge.Provider, error) {
	for _, p := range Providers {
		if p.ID == id {
			return p.make(fields)
		}
	}
	return nil, fmt.Errorf("unknown DNS provider %q", id)
}
