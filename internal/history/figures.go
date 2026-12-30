// Package history keeps how busy the sites and hosts were: a row for every minute of the last week, and for every quarter
// of an hour of the last three months. Averages of averages stay true, because every row knows what it stands for.
package history

import (
	"encoding/json"
	"math"
	"strings"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
)

// Names of figures. Those of a process follow its name and a dot, as in "proxy.cpu".
const (
	Requests = "requests" // per second, as the next three
	Errors   = "errors"
	Refused  = "refused"
	Listed   = "listed"
	Millis   = "millis"  // the median time to answer
	Blocked  = "blocked" // how many attacks, not per second

	CPU         = "cpu"    // percent of all processors
	Memory      = "memory" // bytes, as disk
	Disk        = "disk"
	In          = "in" // bytes per second
	Out         = "out"
	Connections = "connections"
)

// All is the subject that stands for all sites together. It has a row whenever F12 ran.
const All = ""

// SiteSubject and HostSubject name what a row is about. The control host itself has no name.
func SiteSubject(id string) string   { return "site/" + id }
func HostSubject(name string) string { return "host/" + name }

func isSite(subject string) bool { return strings.HasPrefix(subject, "site/") }

// Figures are averages over a time, except Blocked, which is a number. What is missing was zero or not known.
type Figures map[string]float64

func (f Figures) String() string {
	for name, v := range f {
		if v = short(v); v == 0 {
			delete(f, name)
		} else {
			f[name] = v
		}
	}
	raw, err := json.Marshal(f)
	if err != nil { // only for what is not a number
		return "{}"
	}
	return string(raw)
}

// short keeps four digits that matter, since the rest only takes room.
func short(v float64) float64 {
	if v == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if math.Abs(v) >= 10_000 {
		step := math.Pow10(int(math.Floor(math.Log10(math.Abs(v)))) - 3)
		return math.Round(v/step) * step
	}
	step := math.Pow10(3 - int(math.Floor(math.Log10(math.Abs(v)))))
	return math.Round(v*step) / step
}

// sum adds up figures, each with the time it stands for.
type sum struct {
	weight  float64
	values  Figures
	answers float64 // requests behind the time to answer
	millis  float64
}

func (s *sum) add(f Figures, weight float64) {
	if s.values == nil {
		s.values = Figures{}
	}
	s.weight += weight
	for name, v := range f {
		switch name {
		case Blocked:
			s.values[Blocked] += v
		case Millis: // a busy minute says more about it than a quiet one
			s.answers += f[Requests] * weight
			s.millis += v * f[Requests] * weight
		default:
			s.values[name] += v * weight
		}
	}
}

// over returns the averages for a time that can be longer than what was added: a site without a row had no visitors.
func (s *sum) over(weight float64) Figures {
	out := Figures{}
	for name, v := range s.values {
		if name == Blocked {
			out[name] = v
		} else if weight > 0 {
			out[name] = v / weight
		}
	}
	if s.answers > 0 {
		out[Millis] = s.millis / s.answers
	}
	return out
}

func ofSite(s live.Site) Figures {
	return Figures{Requests: s.PerSecond, Errors: s.Errors, Refused: s.Refused, Listed: s.Listed, Millis: s.Millis}
}

func ofMachine(h machine.Health) Figures {
	out := Figures{}
	if h.CPU != nil {
		out[CPU] = h.CPU.Percent
	}
	if h.Memory != nil {
		out[Memory] = float64(h.Memory.Used)
	}
	if h.Disk != nil {
		out[Disk] = float64(h.Disk.Used)
	}
	if h.Network != nil {
		out[In], out[Out] = h.Network.In, h.Network.Out
	}
	if h.Connections != nil {
		out[Connections] = float64(*h.Connections)
	}
	for _, p := range h.Processes {
		out[p.Name+"."+CPU] += p.CPU
		out[p.Name+"."+Memory] += float64(p.Memory)
	}
	return out
}
