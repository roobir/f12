package model

// Backends: pools, their members and how their health is judged.

// Member states, as on BIG-IP.
const (
	MemberEnabled = "enabled"
	MemberDrain   = "drain"   // no new clients; sticky clients and open requests continue
	MemberOffline = "offline" // no new requests at all
)

// Pool is a group of backends that serve the same content.
type Pool struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Algorithm   string      `json:"algorithm"`
	Members     []Member    `json:"members"`
	MinActive   int         `json:"minActive"` // priority group activation threshold
	MonitorID   string      `json:"monitorId,omitempty"`
	Persistence Persistence `json:"persistence"`
	UpstreamTLS UpstreamTLS `json:"upstreamTls"`
	Limits      Limits      `json:"limits"`
	Outlier     Outlier     `json:"outlier"`
	HTTP2       bool        `json:"http2"` // needed for gRPC backends
}

// Member is one backend. Group 0 is primary; higher groups are standby.
type Member struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
	Weight  int    `json:"weight"`
	Group   int    `json:"group"`
	State   string `json:"state"`
}

// Persistence keeps a client on one member. Kind: "", cookie, source or header.
type Persistence struct {
	Kind       string `json:"kind"`
	CookieName string `json:"cookieName,omitempty"`
	TTLSecs    int    `json:"ttlSecs,omitempty"`
	SameSite   string `json:"sameSite,omitempty"`
	Header     string `json:"header,omitempty"`
	// Encrypted hides the address of the member in the cookie. F12 before 0.1.9 serves the pool
	// with an ordinary cookie, but does not save or import it.
	Encrypted bool `json:"encrypted,omitempty"`
}

// UpstreamTLS controls HTTPS to the backends. An empty SNI follows the (rewritten) Host.
type UpstreamTLS struct {
	Enabled bool   `json:"enabled"`
	Verify  bool   `json:"verify"`
	SNI     string `json:"sni,omitempty"`
	CAPEM   string `json:"caPem,omitempty"`
}

// Limits are the circuit breakers; zero means Envoy's default.
type Limits struct {
	MaxConnections  int `json:"maxConnections"`
	MaxPending      int `json:"maxPending"`
	MaxRetries      int `json:"maxRetries"`
	ConnectTimeoutS int `json:"connectTimeoutSecs"`
}

// Outlier is passive health checking on live traffic.
type Outlier struct {
	Enabled      bool `json:"enabled"`
	Errors       int  `json:"errors"`
	EjectSecs    int  `json:"ejectSecs"`
	MaxEjectPerc int  `json:"maxEjectPercent"`
}

// Monitor is an active health check, reusable between pools.
type Monitor struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"` // http, tcp or grpc
	Method   string `json:"method,omitempty"`
	Path     string `json:"path,omitempty"`
	Host     string `json:"host,omitempty"`
	Statuses string `json:"statuses,omitempty"` // "200-299,401"
	Contains string `json:"contains,omitempty"`
	Interval int    `json:"intervalSecs"`
	Timeout  int    `json:"timeoutSecs"`
	Rise     int    `json:"rise"`
	Fall     int    `json:"fall"`
}
