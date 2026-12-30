package acme

// DNS services of companies that sell domains and servers.

import (
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/gandiv5"
	"github.com/go-acme/lego/v5/providers/dns/godaddyv3"
	"github.com/go-acme/lego/v5/providers/dns/hetzner"
	"github.com/go-acme/lego/v5/providers/dns/ionos"
	"github.com/go-acme/lego/v5/providers/dns/namecheap"
	"github.com/go-acme/lego/v5/providers/dns/ovh"
	"github.com/go-acme/lego/v5/providers/dns/porkbun"
)

var registrars = []Provider{
	{ID: "gandi", Label: "Gandi", Help: "Create a personal access token that may manage the technical settings of your domains.",
		Fields: []Field{{"token", "Personal access token", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := gandiv5.NewDefaultConfig()
			c.PersonalAccessToken = f["token"]
			return gandiv5.NewDNSProviderConfig(c)
		}},
	{ID: "godaddy", Label: "GoDaddy", Help: "GoDaddy only opens its API to accounts with 10 or more domains, or with a Discount Domain Club plan.",
		Fields: []Field{{"token", "Personal access token", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := godaddyv3.NewDefaultConfig()
			c.PersonalAccessToken = f["token"]
			return godaddyv3.NewDNSProviderConfig(c)
		}},
	{ID: "hetzner", Label: "Hetzner", Help: "Create an API token with read and write access in the project of the zones, in the Hetzner Console.",
		Fields: []Field{{"token", "API token", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := hetzner.NewDefaultConfig()
			c.APIToken = f["token"]
			return hetzner.NewDNSProviderConfig(c)
		}},
	{ID: "ionos", Label: "IONOS", Help: "Create an API key in the developer portal. Its two parts belong together, with a dot between them.",
		Fields: []Field{{"key", "API key (prefix.secret)", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := ionos.NewDefaultConfig()
			c.APIKey = f["key"]
			return ionos.NewDNSProviderConfig(c)
		}},
	{ID: "namecheap", Label: "Namecheap", Help: "Switch API access on and allow the public address of F12 there. New records can take up to an hour.",
		Fields: []Field{{"user", "User name", false}, {"key", "API key", true}, {"address", "Public IPv4 address of F12", false}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := namecheap.NewDefaultConfig()
			c.APIUser, c.APIKey, c.ClientIP = f["user"], f["key"], f["address"]
			return namecheap.NewDNSProviderConfig(c)
		}},
	{ID: "ovh", Label: "OVHcloud", Help: "Create an application, and a consumer key that may use POST and DELETE on /domain/zone/*.",
		Fields: []Field{{"endpoint", "Endpoint: ovh-eu, ovh-ca or ovh-us", false}, {"key", "Application key", false},
			{"secret", "Application secret", true}, {"consumer", "Consumer key", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := ovh.NewDefaultConfig()
			c.APIEndpoint, c.ApplicationKey, c.ApplicationSecret, c.ConsumerKey = f["endpoint"], f["key"], f["secret"], f["consumer"]
			return ovh.NewDNSProviderConfig(c)
		}},
	{ID: "porkbun", Label: "Porkbun", Help: "Create an API key, and switch API access on for each domain.",
		Fields: []Field{{"key", "API key", true}, {"secret", "Secret API key", true}},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := porkbun.NewDefaultConfig()
			c.APIKey, c.SecretAPIKey = f["key"], f["secret"]
			return porkbun.NewDNSProviderConfig(c)
		}},
}
