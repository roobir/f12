package watch

// Problems with certificates and with the machine that F12 runs on.

import (
	"fmt"
	"strings"
	"time"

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
