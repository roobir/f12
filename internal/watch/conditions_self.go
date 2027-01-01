package watch

// Problems with certificates and with the machine that F12 runs on.

import (
	"fmt"
	"strings"
	"time"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/store"
)

func (v view) certificates(add func(Condition)) {
	for _, c := range v.certs {
		name := strings.Join(c.Names, ", ")
		warn := certSoon
		if c.Source != store.SourceACME {
			warn = requestSoon
		}
		left := time.Unix(c.NotAfter, 0).Sub(v.now)
		out := Condition{Code: CertExpiring, Kind: "certificates", Object: c.ID, Name: name}
		switch {
		case c.NotAfter > 0 && left <= 0:
			out.Severity, out.Message = Critical, "The certificate for "+name+" has expired."
			add(out)
		case c.NotAfter > 0 && left < warn:
			out.Severity, out.Message = Warning, fmt.Sprintf("The certificate for %s expires on %s.", name, time.Unix(c.NotAfter, 0).UTC().Format(time.DateOnly))
			add(out)
		}
		if c.LastError != "" {
			add(Condition{Code: CertFailed, Severity: Warning, Kind: "certificates", Object: c.ID, Name: name, Message: "Ordering the certificate for " + name + " failed: " + c.LastError})
		}
	}
}

func (v view) machine(add func(Condition)) {
	if v.saving != nil {
		add(Condition{Code: DatabaseFailed, Severity: Critical, Kind: "system", Name: "Database", Message: "F12 cannot save: " + v.saving.Error()})
	}
	if v.noAAAA {
		add(Condition{Code: DNSOption, Severity: Warning, Kind: "system", Name: "DNS",
			Message: "This host uses the DNS option no-aaaa, with which a DNS answer can reach a flaw in Debian's C library. Remove it from /etc/resolv.conf."})
	}
	fill := func(code, name, what string, percent float64, rounds int) {
		if percent < nearlyFull {
			return
		}
		c := Condition{Code: code, Severity: Warning, Kind: "system", Name: name, Message: fmt.Sprintf("%s is %.0f%% %s.", name, percent, what), Rounds: rounds}
		if percent >= full && code != CPUHigh {
			c.Severity = Critical
		}
		add(c)
	}
	if d := v.health.Disk; d != nil {
		fill(DiskLow, "The disk", "full", d.Percent(), 1)
	}
	if m := v.health.Memory; m != nil {
		fill(MemoryHigh, "The memory", "full", m.Percent(), lasting)
	}
	if c := v.health.CPU; c != nil {
		fill(CPUHigh, "The processor", "busy", c.Percent, lasting)
	}
}

// systems reports security fixes for the systems below F12 that nobody installs.
func (v view) systems(add func(Condition)) {
	look := func(id, name string, s *base.Status) {
		if s == nil || s.Security() == 0 || s.Job.Running() {
			return
		}
		add(Condition{Code: SystemUpdates, Severity: Warning, Kind: "system", Object: id, Name: name,
			Message: fmt.Sprintf("The system of %s misses %d security fixes. Install them under System.", name, s.Security())})
	}
	look("", "this host", v.base)
	for _, h := range v.hosts {
		if h.Online {
			look(h.ID, h.Name, h.Base)
		}
	}
}

// services reports other systems that F12 talks to.
func (v view) services(add func(Condition)) {
	if v.crowdsec != "" {
		add(Condition{Code: CrowdSecLost, Severity: Warning, Kind: "crowdsec", Name: "CrowdSec", Message: "No news from CrowdSec: " + v.crowdsec})
	}
	if v.syslog != "" {
		add(Condition{Code: SyslogFailed, Severity: Warning, Kind: "system", Name: "Syslog", Message: "The syslog server cannot be reached: " + v.syslog})
	}
	if v.noAddresses {
		add(Condition{Code: CrowdSecEmpty, Severity: Warning, Kind: "crowdsec", Name: "CrowdSec",
			Message: "CrowdSec answers, but has had no address to block for a day. Check there that it is enrolled and that its lists arrive."})
	}
}
