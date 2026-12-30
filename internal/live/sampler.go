package live

// Measuring one Envoy, and adding up what several hosts measured.

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/engine"
)

// maxGap is how far apart two readings may be. Rates over a longer time would be misleading.
// While nobody looks, there are some seconds between them.
const maxGap = 15 * time.Second

// Sampler measures one Envoy. It is not safe for use by several goroutines.
type Sampler struct {
	envoy    envoy
	before   *reading
	outcomes outcomes
	faults   faults
}

// NewSampler measures the Envoy behind an admin socket.
func NewSampler(adminSocket string) *Sampler {
	return &Sampler{envoy: envoy{adminSocket}, outcomes: outcomes{}, faults: faults{path: engine.HealthLog(filepath.Dir(adminSocket))}}
}

// Sample takes a reading. If Envoy does not answer, the sample says that it is down.
func (s *Sampler) Sample(ctx context.Context) Sample {
	now, err := s.envoy.read(ctx)
	if err != nil {
		s.before = nil
		return none()
	}
	if s.before != nil && now.at.Sub(s.before.at) > maxGap {
		s.before = nil
	}
	out := now.since(s.before)
	out.Early = s.before == nil
	s.before = &now
	s.outcomes.update(now)
	s.faults.explain(out.Pools)
	for id, site := range out.Sites {
		site.FailedAt, site.Failing = s.outcomes.failing(id, now.at)
		out.Sites[id] = site
	}
	return out
}

func none() Sample {
	return Sample{At: time.Now().UnixMilli(), Sites: map[string]Site{}, Pools: map[string][]Member{}}
}

// severity decides which state to show when hosts disagree about a member: the worst one, as
// some visitors notice it.
var severity = []string{Healthy, Draining, Offline, Failed}

// Merge adds up what several hosts measured. The time to answer is the average, weighted by traffic.
func Merge(samples []Sample) Sample {
	out, seen := none(), map[string]int{} // on how many hosts a server is known
	out.Hosts = shares(samples)
	for _, s := range samples {
		out.Engine = out.Engine || s.Engine
		out.Early = out.Early || s.Early
		out.Listed += s.Listed
		out.Connections += s.Connections
		out.ScriptErrors += s.ScriptErrors
		for id, site := range s.Sites {
			sum := out.Sites[id]
			if all := sum.PerSecond + site.PerSecond; all > 0 {
				sum.Millis = (sum.Millis*sum.PerSecond + site.Millis*site.PerSecond) / all
			} else {
				sum.Millis = max(sum.Millis, site.Millis)
			}
			sum.PerSecond += site.PerSecond
			sum.Errors += site.Errors
			sum.Refused += site.Refused
			sum.Listed += site.Listed
			sum.Failing = sum.Failing || site.Failing // one host that cannot reach the app is a problem too
			out.Sites[id] = sum
		}
		for id, members := range s.Pools {
			for _, m := range members {
				seen[faultKey(id, m.Host+" "+m.Address)]++
				if m.State == Failed {
					m.FailedOn = []string{s.Host}
				}
				out.Pools[id] = addMember(out.Pools[id], m)
			}
		}
	}
	for id, members := range out.Pools {
		for i := range members {
			members[i].onlySome(seen[faultKey(id, members[i].Host+" "+members[i].Address)])
		}
	}
	return out
}

// shares lists the hosts of each site, always in the same order.
func shares(samples []Sample) map[string][]Share {
	if len(samples) < 2 {
		return nil
	}
	out := map[string][]Share{}
	for _, s := range slices.SortedFunc(slices.Values(samples), func(a, b Sample) int { return strings.Compare(a.Host, b.Host) }) {
		for id, site := range s.Sites {
			out[id] = append(out[id], Share{s.Host, site.PerSecond, site.Errors})
		}
	}
	return out
}

func addMember(list []Member, m Member) []Member {
	i := slices.IndexFunc(list, func(x Member) bool { return x.Host == m.Host && x.Address == m.Address })
	if i < 0 {
		list = append(list, m)
		slices.SortFunc(list, func(a, b Member) int { return strings.Compare(a.Address, b.Address) })
		return list
	}
	list[i].Active += m.Active
	list[i].FailedOn = append(list[i].FailedOn, m.FailedOn...)
	if slices.Index(severity, m.State) > slices.Index(severity, list[i].State) {
		list[i].State, list[i].Fault = m.State, m.Fault
	}
	return list
}
