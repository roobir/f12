package watch

// What counts as a problem. The codes are stable: other systems may filter by them.

import (
	"fmt"
	"slices"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// Codes.
const (
	EngineDown     = "ENGINE_DOWN"
	SiteDown       = "SITE_DOWN"
	ServerDown     = "SERVER_DOWN"
	ErrorRateHigh  = "ERROR_RATE_HIGH"
	ScriptFailed   = "SCRIPT_FAILED"
	AttackWave     = "ATTACK_WAVE"
	HostLost       = "HOST_LOST"
	HostFailed     = "HOST_FAILED"
	CertExpiring   = "CERT_EXPIRING"
	CertFailed     = "CERT_FAILED"
	ConfigProblem  = "CONFIG_PROBLEM"
	CrowdSecLost   = "CROWDSEC_LOST"
	SyslogFailed   = "SYSLOG_FAILED"
	CrowdSecEmpty  = "CROWDSEC_EMPTY"
	DiskLow        = "DISK_LOW"
	MemoryHigh     = "MEMORY_HIGH"
	CPUHigh        = "CPU_HIGH"
	DatabaseFailed = "DATABASE_FAILED"
)

const (
	full, nearlyFull = 97, 90 // percent
	lasting          = 4      // rounds, about two minutes: a short peak is normal
	errorShare       = 0.05
	enoughTraffic    = 1.0 // requests per second; a share of less says little
	waveSize         = 200 // requests that look like attacks, within waveTime
	waveTime         = 5 * time.Minute
	certSoon         = 14 * 24 * time.Hour
	requestSoon      = 30 * 24 * time.Hour // an authority that signs by hand needs time
)

// view is everything that one round looks at.
type view struct {
	now              time.Time
	config           *model.Config // that is live
	problem          string        // of the live settings
	local            bool          // this host carries traffic
	sample           live.Sample
	scripts          int64 // requests on which a script failed during this look
	hosts            []hosts.View
	certs            []store.Certificate
	attacks          []store.AttackCount // within waveTime
	crowdsec, syslog string              // why there is no contact
	noAddresses      bool                // from CrowdSec, for a day
	health           machine.Health
	saving           error
}

func (v view) conditions() (found []Condition, blind []string) {
	add := func(c Condition) { found = append(found, c) }
	if v.sample.Engine {
		v.traffic(add)
	} else {
		blind = []string{SiteDown, ServerDown, ErrorRateHigh, ScriptFailed}
		if v.local {
			add(Condition{Code: EngineDown, Severity: Critical, Name: "This host", Message: "The proxy engine does not run, so this host serves no site."})
		}
	}
	v.fleet(add)
	v.certificates(add)
	v.machine(add)
	return found, blind
}

func (v view) traffic(add func(Condition)) {
	for _, p := range v.config.Pools {
		for _, m := range v.sample.Pools[p.ID] {
			if m.State == live.Failed {
				add(Condition{Code: ServerDown, Severity: Warning, Kind: "pools", Object: p.ID + " " + m.Address, Name: p.Name,
					Message: fmt.Sprintf("Server %s in pool %s fails its health check%s.", m.Address, p.Name, because(m))})
			}
		}
	}
	for _, s := range v.config.Sites {
		if !s.Enabled || s.MaintenanceOn {
			continue
		}
		members := v.sample.Pools[s.PoolID]
		traffic := v.sample.Sites[s.ID]
		down := Condition{Code: SiteDown, Severity: Critical, Kind: "sites", Object: s.ID, Name: s.Name}
		switch {
		case len(members) > 0 && !slices.ContainsFunc(members, func(m live.Member) bool { return m.State != live.Failed && m.State != live.Offline }):
			down.Message = s.Name + " has no server that answers" + firstReason(members) + "."
			add(down)
		case traffic.Failing:
			down.Message = s.Name + " does not answer: the last requests all failed with 502, 503 or 504."
			add(down)
		}
		if t := traffic; t.PerSecond >= enoughTraffic && t.Errors >= errorShare*t.PerSecond {
			add(Condition{Code: ErrorRateHigh, Severity: Warning, Kind: "sites", Object: s.ID, Name: s.Name, Rounds: 2,
				Message: fmt.Sprintf("%.0f%% of the requests to %s fail (5xx).", min(100, 100*t.Errors/t.PerSecond), s.Name)})
		}
	}
	if v.scripts > 0 {
		add(Condition{Code: ScriptFailed, Severity: Warning, Kind: "scripts", Name: "Scripts",
			Message: "A script of a site fails on some requests. The container log names it and the line."})
	}
	for _, a := range v.attacks {
		i := slices.IndexFunc(v.config.Sites, func(s model.Site) bool { return s.ID == a.Site })
		if n := a.Blocked + a.Learned + a.Dropped; i >= 0 && n >= waveSize {
			name := v.config.Sites[i].Name
			add(Condition{Code: AttackWave, Severity: Warning, Kind: "attacks", Object: a.Site, Name: name,
				Message: fmt.Sprintf("The attack filter found %d requests to %s within %d minutes.", n, name, int(waveTime.Minutes()))})
		}
	}
}

func (v view) fleet(add func(Condition)) {
	for _, h := range v.hosts {
		switch {
		case !h.Online:
			add(Condition{Code: HostLost, Severity: Critical, Kind: "hosts", Object: h.ID, Name: h.Name, Message: "No contact with " + h.Name + ". It keeps serving its last settings."})
		case !h.EngineUp:
			add(Condition{Code: HostFailed, Severity: Critical, Kind: "hosts", Object: h.ID, Name: h.Name, Message: "The proxy engine on " + h.Name + " does not run."})
		case h.State == hosts.Rejected:
			add(Condition{Code: HostFailed, Severity: Warning, Kind: "hosts", Object: h.ID, Name: h.Name, Message: h.Name + " refused the newest settings: " + h.Problem})
		}
	}
	if v.problem != "" {
		add(Condition{Code: ConfigProblem, Severity: Warning, Kind: "settings", Name: "Live settings", Message: v.problem, Rounds: 2})
	}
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
