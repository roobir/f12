package api

// The text that programs for metrics read: https://prometheus.io/docs/instrumenting/exposition_formats/

import (
	"bytes"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/roobir/f12/internal/history"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
)

type exposition struct{ bytes.Buffer }

// family begins the lines of one metric, which have to stay together.
func (e *exposition) family(name, kind, help string) func(value float64, labels ...string) {
	started := false
	return func(value float64, labels ...string) {
		if !started {
			e.WriteString("# HELP " + name + " " + help + "\n# TYPE " + name + " " + kind + "\n")
			started = true
		}
		pairs := []string{}
		for i := 0; i+1 < len(labels); i += 2 {
			pairs = append(pairs, labels[i]+`="`+escape.Replace(labels[i+1])+`"`)
		}
		e.WriteString(name + "{" + strings.Join(pairs, ",") + "} " + strconv.FormatFloat(value, 'g', -1, 64) + "\n")
	}
}

var escape = strings.NewReplacer("\\", `\\`, "\n", `\n`, `"`, `\"`)

func (s *Server) exposition(certificates []store.Certificate) []byte {
	e := &exposition{}
	e.family("f12_info", "gauge", "The version of F12.")(1, "version", release.Current)
	active, _ := s.Control.Active()
	sites, pools := map[string]string{}, map[string]string{}
	for _, x := range active.Config.Sites {
		sites[x.ID] = x.Name
	}
	for _, x := range active.Config.Pools {
		pools[x.ID] = x.Name
	}
	e.traffic(s.History.Totals(), sites)
	if now := s.Live.Last(); now != nil {
		e.now(*now, sites, pools)
	}
	e.machines(s.machines())
	expiry := e.family("f12_certificate_expires_timestamp_seconds", "gauge", "When a certificate ends, in Unix time.")
	for _, c := range certificates {
		if c.NotAfter > 0 {
			expiry(float64(c.NotAfter), "names", strings.Join(c.Names, " "))
		}
	}
	return e.Bytes()
}

func (e *exposition) traffic(totals map[string]history.Figures, sites map[string]string) {
	for _, m := range []struct{ name, figure, help string }{
		{"f12_requests_total", history.Requests, "Requests that a site answered."},
		{"f12_errors_total", history.Errors, "Answers with a status from 500."},
		{"f12_limited_total", history.Refused, "Requests over the limit of a site."},
		{"f12_listed_total", history.Listed, "Requests from addresses that CrowdSec lists."},
		{"f12_attacks_blocked_total", history.Blocked, "Attacks that the filter blocked, at most 60 a minute from one visitor."},
	} {
		add := e.family(m.name, "counter", m.help+" It starts at zero with F12.")
		for _, id := range slices.Sorted(maps.Keys(sites)) {
			add(math.Floor(totals[history.SiteSubject(id)][m.figure]), "site", sites[id])
		}
	}
}

func (e *exposition) now(s live.Sample, sites, pools map[string]string) {
	median := e.family("f12_response_median_seconds", "gauge", "Half of the answers of a site are faster.")
	for _, id := range slices.Sorted(maps.Keys(sites)) {
		if site, known := s.Sites[id]; known {
			median(site.Millis/1000, "site", sites[id])
		}
	}
	up := e.family("f12_server_up", "gauge", "Whether a server of a pool gets requests: 1 or 0.")
	for _, id := range slices.Sorted(maps.Keys(s.Pools)) {
		for _, m := range s.Pools[id] {
			ok := 0.0
			if m.State == live.Healthy || m.State == live.Unchecked {
				ok = 1
			}
			up(ok, "pool", pools[id], "server", m.Host, "address", m.Address)
		}
	}
}

func (e *exposition) machines(list []machineView) {
	metrics := []struct {
		name, help string
		read       func(m machineView, add func(value float64, labels ...string))
	}{
		{"f12_cpu_percent", "Use of all processors of a host.", func(m machineView, add func(float64, ...string)) {
			if m.CPU != nil {
				add(m.CPU.Percent)
			}
		}},
		{"f12_memory_bytes", "Memory in use on a host.", func(m machineView, add func(float64, ...string)) {
			if m.Memory != nil {
				add(float64(m.Memory.Used))
			}
		}},
		{"f12_disk_bytes", "Disk in use on a host.", func(m machineView, add func(float64, ...string)) {
			if m.Disk != nil {
				add(float64(m.Disk.Used))
			}
		}},
		{"f12_connections", "Open connections to the proxy.", func(m machineView, add func(float64, ...string)) {
			if m.Connections != nil {
				add(float64(*m.Connections))
			}
		}},
		{"f12_network_bytes_per_second", "Traffic on the network cards.", func(m machineView, add func(float64, ...string)) {
			if m.Network != nil {
				add(m.Network.In, "direction", "in")
				add(m.Network.Out, "direction", "out")
			}
		}},
		{"f12_process_cpu_percent", "Use of one processor by a part of F12.", func(m machineView, add func(float64, ...string)) {
			for _, p := range m.Processes {
				add(p.CPU, "process", p.Name)
			}
		}},
		{"f12_process_memory_bytes", "Memory of a part of F12.", func(m machineView, add func(float64, ...string)) {
			for _, p := range m.Processes {
				add(float64(p.Memory), "process", p.Name)
			}
		}},
	}
	for _, metric := range metrics {
		add := e.family(metric.name, "gauge", metric.help)
		for _, m := range list {
			metric.read(m, func(value float64, labels ...string) { add(value, append([]string{"host", m.Host}, labels...)...) })
		}
	}
}
