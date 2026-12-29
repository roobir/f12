// Package base keeps the system below F12 up to date, where F12 runs without a container image: Debian in an LXC
// container or a virtual machine. F12 itself has no rights there. So a small helper runs as root and knows a few
// fixed commands. None of them takes anything from F12 that could end up in a command line.
package base

import "time"

// Socket is where the helper answers. systemd makes it, and only F12's group can open it.
const Socket = "/run/f12-base.sock"

// Commands of the helper, as paths of its interface.
const (
	Check        = "check"         // looks for updates
	Update       = "update"        // installs all of them
	Restart      = "restart"       // restarts this machine
	AutomaticOn  = "automatic-on"  // installs security fixes every night
	AutomaticOff = "automatic-off" // only looks every night
	nightly      = "nightly"       // for the timer
)

// Known reports whether the control host may ask for a command.
func Known(command string) bool {
	switch command {
	case Check, Update, Restart, AutomaticOn, AutomaticOff:
		return true
	}
	return false
}

// Status is the state of the system below F12.
type Status struct {
	System    string    `json:"system"`              // such as Debian GNU/Linux 13 (trixie)
	CheckedAt int64     `json:"checkedAt,omitempty"` // Unix seconds; zero is never
	Packages  []Package `json:"packages"`            // that have an update
	Automatic bool      `json:"automatic"`
	// Stale are services that still run on files that an update replaced. A restart ends that.
	Stale []string `json:"stale,omitempty"`
	// Loose says that this container still has the programs of a general system, which F12 does not need.
	Loose bool `json:"loose,omitempty"`
	Job   *Job `json:"job,omitempty"` // the last one, or the one that runs
}

// Security counts updates that close a gap.
func (s *Status) Security() int {
	n := 0
	for _, p := range s.Packages {
		if p.Security {
			n++
		}
	}
	return n
}

// Package is one part of the system with an update.
type Package struct {
	Name     string `json:"name"`
	From     string `json:"from,omitempty"` // empty for a new one
	To       string `json:"to"`
	Security bool   `json:"security,omitempty"`
}

// Job is a command that takes a while.
type Job struct {
	Command string   `json:"command"`
	Started int64    `json:"started"`
	Ended   int64    `json:"ended,omitempty"`
	Percent int      `json:"percent"`
	Doing   string   `json:"doing,omitempty"` // in the words of apt
	Log     []string `json:"log"`
	Problem string   `json:"problem,omitempty"`
}

// Running reports whether it has not ended yet.
func (j *Job) Running() bool { return j != nil && j.Ended == 0 }

const (
	maxLog  = 300 // lines
	maxLine = 300
	within  = 30 * time.Minute // a job that takes longer hangs
)
