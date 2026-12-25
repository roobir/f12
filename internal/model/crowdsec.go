package model

// Blocking addresses with a bad reputation, as a CrowdSec server knows them.

import "net/url"

// What happens to requests from addresses on the list.
const (
	CrowdSecOff   = ""
	CrowdSecWatch = "watch" // only counts them
	CrowdSecBlock = "block"
)

// CrowdSec says where the list comes from and how to use it. The key is stored apart from it.
type CrowdSec struct {
	Mode  string `json:"mode"`
	URL   string `json:"url"`
	CAPEM string `json:"caPem,omitempty"`
	// NeverBlock are networks that stay welcome whatever the list says. Trusted proxies always do,
	// because all of their visitors would be blocked with them.
	NeverBlock []string `json:"neverBlock"`
}

// On reports whether F12 needs the list.
func (c *CrowdSec) On() bool { return c != nil && c.Mode != CrowdSecOff }

func (c *CrowdSec) validate(k checker) {
	if !c.On() {
		return
	}
	k.check(c.Mode == CrowdSecWatch || c.Mode == CrowdSecBlock, "crowdSec.mode", "unknown way to use CrowdSec %q", c.Mode)
	u, err := url.Parse(c.URL)
	k.check(err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "",
		"crowdSec.url", "enter the address of CrowdSec, such as http://crowdsec:8080")
	checkCIDRs(k, "crowdSec.neverBlock", c.NeverBlock)
}
