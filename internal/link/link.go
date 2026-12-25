// Package link is what the control host and the other hosts say to each other. Hosts always open
// the connection, so a firewall between them needs one rule, from the edge inwards. Agents may be
// one MINOR version older than the control host: fields may be added here, never changed.
package link

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/waf/attack"
)

// Port is where the control host listens for other hosts.
const Port = 8182

// Paths of the control host's interface for hosts.
const (
	JoinPath   = "/v1/join"    // with a join code instead of a certificate
	RenewPath  = "/v1/renew"   // a new certificate
	ConfigPath = "/v1/config"  // waits until there is something newer than ?have=
	ReportPath = "/v1/report"  // how the host is doing
	AttackPath = "/v1/attacks" // what its attack filter found
	RulesPath  = "/v1/rules/"  // and a version: a pack of firewall rules
	BlockPath  = "/v1/blocked" // waits like ConfigPath, for the list of blocked addresses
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
	// Millis is how long the control host took to answer the report before this one; zero if that is not
	// known. Missed counts reports without an answer within MissedWithin.
	Millis float64 `json:"millis,omitempty"`
	Missed int     `json:"missed,omitempty"`
	// Standby says that the health check fails on request.
	Standby bool    `json:"standby,omitempty"`
	Shared  *Shared `json:"shared,omitempty"`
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

// Reply tells the host whether someone is looking at live figures, and whether it should be on standby.
type Reply struct {
	Watched bool `json:"watched"`
	// Standby is missing in answers of an older control host, which means: leave it as it is.
	Standby *bool `json:"standby,omitempty"`
}

// Code is what an administrator carries from the control host to a new one.
type Code struct {
	Address     string `json:"a"` // host:port of the control host
	Fingerprint string `json:"f"` // of the internal authority
	Secret      string `json:"s"` // works once
}

const codePrefix = "f12join_"

// ErrBadCode means a join code was not copied completely.
var ErrBadCode = errors.New("this is not a complete join code; copy it again")

// String encodes the code.
func (c Code) String() string {
	raw, err := json.Marshal(c) //nolint:gosec // carrying the secret is the purpose of a code
	if err != nil {
		panic(err) // three strings always encode
	}
	return codePrefix + base64.RawURLEncoding.EncodeToString(raw)
}

// ParseCode is the reverse of String.
func ParseCode(text string) (Code, error) {
	var c Code
	body, ok := strings.CutPrefix(strings.TrimSpace(text), codePrefix)
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if !ok || err != nil || json.Unmarshal(raw, &c) != nil || c.Address == "" || c.Fingerprint == "" || c.Secret == "" {
		return Code{}, ErrBadCode
	}
	return c, nil
}
