// Package model holds F12's configuration objects: what an operator edits, what a snapshot
// freezes and what the compiler turns into Envoy resources. It knows nothing about Envoy.
package model

// Config is the complete, self-contained configuration. Object references are by ID.
type Config struct {
	Sites    []Site           `json:"sites"`
	Pools    []Pool           `json:"pools"`
	Monitors []Monitor        `json:"monitors"`
	Rewrites []RewriteProfile `json:"rewrites"`
	TLS      []TLSProfile     `json:"tls"`
	WAF      []WAFProfile     `json:"waf"`
	Scripts  []Script         `json:"scripts,omitempty"`
	// Apps are those that people described themselves, beside BuiltInApps.
	Apps []App `json:"apps,omitempty"`
	// Endpoints describe what apps answer to.
	Endpoints []EndpointList `json:"endpoints,omitempty"`
	// Identity lists where visitors can sign in.
	Identity []IdentityProvider `json:"identity,omitempty"`
	Settings Settings           `json:"settings"`
}

// Settings are the appliance-wide traffic settings.
type Settings struct {
	// TrustedProxies are CIDRs (e.g. a Cloudflare Tunnel) whose X-Forwarded-For is believed.
	TrustedProxies []string `json:"trustedProxies"`
	HTTP3          bool     `json:"http3"`
	// PublicHTTPSPort is the port clients use; containers usually map it to another one.
	PublicHTTPSPort int `json:"publicHttpsPort"`
	// TryForSecs is how long one host of a group carries traffic with new settings before the
	// others get them.
	TryForSecs int `json:"tryForSecs"`
	// CrowdSec blocks addresses with a bad reputation.
	CrowdSec *CrowdSec `json:"crowdSec,omitempty"`
	// Patches says what virtual patches do. Without it, all of them watch.
	Patches *Patches `json:"patches,omitempty"`
}

// Site kinds.
const (
	KindHTTP        = "http"
	KindTCP         = "tcp"
	KindPassthrough = "passthrough"
)

// Site is a virtual server: the hostnames (or port) clients connect to and where traffic goes.
type Site struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Enabled   bool     `json:"enabled"`
	Kind      string   `json:"kind"`
	Hostnames []string `json:"hostnames"`
	// Port is the listening port of a plain TCP site.
	Port      int      `json:"port,omitempty"`
	PoolID    string   `json:"poolId"`
	RewriteID string   `json:"rewriteId,omitempty"`
	TLSID     string   `json:"tlsId,omitempty"`
	ScriptIDs []string `json:"scriptIds,omitempty"` // in the order in which they run
	AllowHTTP bool     `json:"allowHttp"`           // false redirects plain HTTP to HTTPS
	IdleSecs  int      `json:"idleSecs"`            // no bytes for this long ends a request; 0 = 300
	AllowFrom []string `json:"allowFrom"`           // client networks; empty allows everyone
	Limit     *Limit   `json:"limit,omitempty"`
	SignIn    *SignIn  `json:"signIn,omitempty"`
	// AnyReputation also lets addresses in that CrowdSec lists.
	AnyReputation bool    `json:"anyReputation,omitempty"`
	MaintenanceOn bool    `json:"maintenance"`
	Rules         []Rule  `json:"rules"`
	WAF           SiteWAF `json:"waf"`
	// Groups are the host groups that serve the site; empty means DefaultGroup.
	Groups []string `json:"groups,omitempty"`
}

// Rule is one local traffic policy entry; the first match wins.
type Rule struct {
	Name          string            `json:"name"`
	PathKind      string            `json:"pathKind"` // prefix, exact or regex
	Path          string            `json:"path"`
	Method        string            `json:"method,omitempty"`
	HeaderName    string            `json:"headerName,omitempty"`
	HeaderValue   string            `json:"headerValue,omitempty"`
	AllowFrom     []string          `json:"allowFrom,omitempty"` // replaces the site's list
	Limit         *Limit            `json:"limit,omitempty"`     // replaces the site's limit, and counts on its own
	Open          bool              `json:"open,omitempty"`      // needs no sign-in, for programs that cannot
	Action        string            `json:"action"`              // pool, redirect or deny
	PoolID        string            `json:"poolId,omitempty"`
	CanaryPoolID  string            `json:"canaryPoolId,omitempty"`
	CanaryPercent int               `json:"canaryPercent,omitempty"`
	RedirectTo    string            `json:"redirectTo,omitempty"`
	PathRewrite   string            `json:"pathRewrite,omitempty"`
	SetHeaders    map[string]string `json:"setHeaders,omitempty"`
	RemoveHeaders []string          `json:"removeHeaders,omitempty"`
}

// RewriteProfile presents a different Host to the backend and undoes it on the way back.
type RewriteProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Match is a hostname, a *.suffix wildcard or, with Regex, an RE2 expression; To uses $1.
	Match    string `json:"match"`
	To       string `json:"to"`
	Regex    bool   `json:"regex"`
	Origin   bool   `json:"origin"`   // rewrite Origin and Referer
	Location bool   `json:"location"` // map redirects back
	Cookies  bool   `json:"cookies"`  // map cookie domains back
}

// TLSProfile is the client-facing TLS policy.
type TLSProfile struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	MinVersion  string   `json:"minVersion"` // 1.2 or 1.3
	Ciphers     []string `json:"ciphers,omitempty"`
	HSTSSecs    int      `json:"hstsSecs"`
	ClientCAPEM string   `json:"clientCaPem,omitempty"` // set = client certificate required
}
