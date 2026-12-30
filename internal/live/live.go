// Package live turns Envoy's counters into the figures on the overview page: requests per
// second and latency per site, and the health of every pool member.
package live

// Site is the traffic of one site over the last interval.
type Site struct {
	PerSecond float64 `json:"perSecond"`
	Errors    float64 `json:"errorsPerSecond"`  // 5xx answers
	Refused   float64 `json:"refusedPerSecond"` // over the request limit; not part of PerSecond
	Listed    float64 `json:"listedPerSecond"`  // from addresses that CrowdSec lists, blocked or only counted
	Millis    float64 `json:"millis"`           // median time to answer
	// Failing says that the last requests all ended with 502, 503 or 504, so nothing behind F12 answers.
	Failing bool `json:"failing,omitempty"`
	// FailedAt is when the last of them failed, in milliseconds by the clock of the host.
	FailedAt int64 `json:"failedAt,omitempty"`
}

// Share is what one host carries of a site.
type Share struct {
	Host      string  `json:"host"` // empty for the control host itself
	PerSecond float64 `json:"perSecond"`
	Errors    float64 `json:"errorsPerSecond"`
}

// Member states as shown to the operator.
const (
	Healthy  = "healthy"
	Draining = "draining"
	Offline  = "offline"
	Failed   = "failed"
	// Unchecked is a member that would get requests, but that nobody asks whether it works.
	Unchecked = "unchecked"
)

// Member is one pool member as Envoy sees it.
type Member struct {
	Host    string `json:"host"` // as configured, e.g. a container name
	Address string `json:"address"`
	State   string `json:"state"`
	Active  int    `json:"active"` // requests in progress
	// Fault is set while the server fails its health check. Problem says the same in words.
	Fault   *Fault `json:"fault,omitempty"`
	Problem string `json:"problem,omitempty"`
	// FailedOn are the hosts that cannot use the server, if others can. An empty name is the control host.
	FailedOn []string `json:"failedOn,omitempty"`
}

// Sample is one moment.
type Sample struct {
	At     int64 `json:"at"` // milliseconds
	Engine bool  `json:"engineUp"`
	// Listed counts requests from listed addresses since the proxy started.
	Listed int64 `json:"listed"`
	// Connections are open to the proxy now.
	Connections int64 `json:"connections"`
	// ScriptErrors counts requests on which a script failed since the proxy started.
	ScriptErrors int64               `json:"scriptErrors"`
	Sites        map[string]Site     `json:"sites"`
	Pools        map[string][]Member `json:"pools"`
	// Host is where this was measured. Hosts splits the traffic of each site, if several hosts carry traffic.
	Host  string             `json:"host,omitempty"`
	Hosts map[string][]Share `json:"hosts,omitempty"`
	// Early says that something is missing: a rate needs two readings, and other hosts need a moment to send theirs.
	Early bool `json:"early,omitempty"`
}

// Open returns the open connections, or nil if the proxy did not answer.
func (s Sample) Open() *int64 {
	if !s.Engine {
		return nil
	}
	return &s.Connections
}
