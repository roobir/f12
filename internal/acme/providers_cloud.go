package acme

// DNS services of the large clouds, and Infoblox, which companies run themselves.

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v14/pkg/edgegrid"
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/azuredns"
	"github.com/go-acme/lego/v5/providers/dns/edgedns"
	"github.com/go-acme/lego/v5/providers/dns/gcloud"
	"github.com/go-acme/lego/v5/providers/dns/infoblox"
	"github.com/go-acme/lego/v5/providers/dns/route53"
)

var clouds = []Provider{
	{ID: "edgedns", Label: "Akamai Edge DNS", Help: "Create an API client with read and write access to DNS zones. Its .edgerc file has these values.",
		Fields: []Field{{"host", "Host", false}, {"clientToken", "Client token", true}, {"clientSecret", "Client secret", true},
			{"accessToken", "Access token", true}, {"accountKey", "Account switch key, optional", false}},
		optional: []string{"accountKey"},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := edgedns.NewDefaultConfig()
			c.Config = &edgegrid.Config{Host: bareHost(f["host"]), ClientToken: f["clientToken"], ClientSecret: f["clientSecret"],
				AccessToken: f["accessToken"], AccountKey: f["accountKey"], MaxBody: c.MaxBody}
			return edgedns.NewDNSProviderConfig(c)
		}},
	{ID: "azuredns", Label: "Azure DNS", Help: "Register an app in Microsoft Entra ID, and give it the role DNS Zone Contributor for the zones you need.",
		Fields: []Field{{"tenant", "Tenant ID", false}, {"client", "Client ID", false}, {"secret", "Client secret", true},
			{"subscription", "Subscription ID, optional", false}, {"group", "Resource group, optional", false}},
		optional: []string{"subscription", "group"},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := azuredns.NewDefaultConfig()
			c.AuthMethod = "env" // only these three, and never what else the machine offers
			c.TenantID, c.ClientID, c.ClientSecret = f["tenant"], f["client"], f["secret"]
			c.SubscriptionID, c.ResourceGroup = f["subscription"], f["group"]
			return newLazy(c.PropagationTimeout, c.PollingInterval, func() (challenge.Provider, error) { return azuredns.NewDNSProviderConfig(c) }), nil
		}},
	{ID: "gcloud", Label: "Google Cloud DNS", Help: "Create a service account with the role DNS Administrator, and paste its key, the whole JSON file.",
		Fields: []Field{{"key", "Service account key (JSON)", true}},
		Long:   []string{"key"},
		make: func(f map[string]string) (challenge.Provider, error) {
			return gcloud.NewDNSProviderServiceAccountKey([]byte(f["key"]))
		}},
	{ID: "infoblox", Label: "Infoblox", Help: "A user of the grid manager that may change TXT records in the view.",
		Fields: []Field{{"host", "Grid manager, a name or address", false}, {"username", "User name", false}, {"password", "Password", true},
			{"view", "DNS view, External if empty", false}, {"version", "WAPI version, 2.11 if empty", false},
			{"ca", "Its certificate authority (PEM), if not a public one", false}},
		optional: []string{"view", "version", "ca"}, Long: []string{"ca"},
		make: makeInfoblox},
	{ID: "route53", Label: "Amazon Route 53", Help: "An access key of a user that may list hosted zones and change their records.",
		Fields: []Field{{"key", "Access key ID", false}, {"secret", "Secret access key", true}, {"zone", "Hosted zone ID, optional", false},
			{"role", "Role to assume (ARN), optional", false}},
		optional: []string{"zone", "role"},
		make: func(f map[string]string) (challenge.Provider, error) {
			c := route53.NewDefaultConfig()
			c.AccessKeyID, c.SecretAccessKey, c.HostedZoneID, c.AssumeRoleArn = f["key"], f["secret"], f["zone"], f["role"]
			c.Region = "us-east-1" // Route 53 is the same everywhere, but the library wants to know one
			return route53.NewDNSProviderConfig(c)
		}},
}

// makeInfoblox passes the certificate authority on in a file, as the library only takes the name of one. It reads it at once.
func makeInfoblox(f map[string]string) (challenge.Provider, error) {
	c := infoblox.NewDefaultConfig()
	c.Host, c.Username, c.Password = bareHost(f["host"]), f["username"], f["password"]
	if f["view"] != "" {
		c.DNSView = f["view"]
	}
	if f["version"] != "" {
		c.WapiVersion = f["version"]
	}
	if f["ca"] == "" {
		return infoblox.NewDNSProviderConfig(c)
	}
	if !x509.NewCertPool().AppendCertsFromPEM([]byte(f["ca"])) { // the library would go on without checking certificates at all
		return nil, errors.New("the certificate authority of Infoblox must be a certificate in PEM format")
	}
	file, err := os.CreateTemp("", "infoblox-ca")
	if err != nil {
		return nil, fmt.Errorf("prepare the certificate authority of Infoblox: %w", err)
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(f["ca"])
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, fmt.Errorf("prepare the certificate authority of Infoblox: %w", err)
	}
	c.CACertificate = file.Name()
	return infoblox.NewDNSProviderConfig(c)
}

// bareHost takes an address as people copy it, such as https://host/.
func bareHost(s string) string {
	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(s), "https://"), "/")
}
