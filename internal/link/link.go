// Package link is what the control host and the other hosts say to each other. Hosts always open
// the connection, so a firewall between them needs one rule, from the edge inwards. Agents may be
// one MINOR version older than the control host: fields may be added here, never changed.
package link

import (
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/waf/attack"
)

// Port is where the control host listens for other hosts.
const Port = 8182

// Paths of the control host's interface for hosts.
const (
	JoinPath   = "/v1/join"     // with a join code instead of a certificate
	RenewPath  = "/v1/renew"    // a new certificate
	ConfigPath = "/v1/config"   // waits until there is something newer than ?have=
	ReportPath = "/v1/report"   // how the host is doing
	AttackPath = "/v1/attacks"  // what its attack filter found
	AccessPath = "/v1/requests" // what visitors asked it for, for the syslog export
	RulesPath  = "/v1/rules/"   // and a version: a pack of firewall rules
	UpdatePath = "/v1/update/"  // with a version and a file: F12 itself, for hosts that Reply.Update asks
	BlockPath  = "/v1/blocked"  // waits like ConfigPath, for the list of blocked addresses
)

const (
	// PollFor is how long ConfigPath waits before it answers "nothing new".
	PollFor = 20 * time.Second
	// MissedWithin is how long a host remembers a report that got no answer.
	MissedWithin = 10 * time.Minute
	// VersionHeader names the configuration in an answer of ConfigPath.
	VersionHeader = "F12-Version"
	// MaxConfig limits a configuration; a thousand pools need a few megabytes.
	MaxConfig = 64 << 20
)

// JoinRequest asks for a first certificate. Request is a certificate request in DER.
type JoinRequest struct {
	Secret  string `json:"secret"`
	Request []byte `json:"request"`
	Version string `json:"version"`
	Engine  string `json:"engine"`
}

// RenewRequest asks for the next certificate.
type RenewRequest struct {
	Request []byte `json:"request"`
}

// Certificate answers both. Authority lists everything to trust from now on.
type Certificate struct {
	Certificate []byte `json:"certificate"` // PEM
	Authority   []byte `json:"authority"`   // PEM
}

// Report is what a host says about itself every few seconds.
type Report struct {
	Version  string `json:"version"`
	Engine   string `json:"engine"`
	EngineUp bool   `json:"engineUp"`
	// Config is the newest configuration the host received. Problem says why its proxy refused
	// it; Waiting means that the proxy has not answered yet.
	Config  string       `json:"config"`
	Problem string       `json:"problem,omitempty"`
	Waiting bool         `json:"waiting,omitempty"`
	Sample  *live.Sample `json:"sample,omitempty"`
	// Machine is how the computer of the host is doing. An older host does not say it.
	Machine *machine.Health `json:"machine,omitempty"`
	// Millis is how long the control host took to answer the report before this one; zero if that is not
	// known. Missed counts reports without an answer within MissedWithin.
	Millis float64 `json:"millis,omitempty"`
	Missed int     `json:"missed,omitempty"`
	// Standby says that the health check fails on request.
	Standby bool    `json:"standby,omitempty"`
	Shared  *Shared `json:"shared,omitempty"`
	// Served has the fingerprint of the certificate that the proxy shows, for each name in Reply.Check.
	Served map[string]string `json:"served,omitempty"`
	// Started is when this F12 started, in Unix seconds. An older host does not say it.
	Started int64 `json:"started,omitempty"`
	// Updates says how updates from the control host go; missing if this host cannot take them.
	Updates *Updates `json:"updates,omitempty"`
	// Base is the state of the system below F12; missing where a container image brings it.
	Base *base.Status `json:"base,omitempty"`
}

// Updates is what a host says about versions from its control host.
type Updates struct {
	Platform string `json:"platform"` // GOOS/GOARCH
	// Tried is the version that the control host asked for last, and Problem why it was not installed.
	Tried   string `json:"tried,omitempty"`
	Problem string `json:"problem,omitempty"`
	// Undone is why the last update was undone, if it was.
	Undone string `json:"undone,omitempty"`
}

// Shared is an address that two hosts share; only one of them has it at a time.
type Shared struct {
	Address string `json:"address"`
	Here    bool   `json:"here"`
}

// Attacks are the newest events of a host, at most attack.MaxBatch.
type Attacks struct {
	Events []attack.Event `json:"events"`
}

// Requests are what visitors asked a host for, at most access.MaxBatch.
type Requests struct {
	Requests []access.Request `json:"requests"`
	Dropped  int64            `json:"dropped,omitempty"`
}

// Reply tells the host whether someone is looking at live figures, and whether it should be on standby.
type Reply struct {
	Watched bool `json:"watched"`
	// Standby is missing in answers of an older control host, which means: leave it as it is.
	Standby *bool `json:"standby,omitempty"`
	// Check are names to look up as a visitor would, for the next report. An older host ignores it.
	Check []string `json:"check,omitempty"`
	// Update is a version to install now, from UpdatePath. The host checks its signature itself.
	Update string `json:"update,omitempty"`
	// Base is a command for the helper of the system, see package base. It is said once: a restart must not repeat itself.
	Base string `json:"base,omitempty"`
}
