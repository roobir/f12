package live

// Forgetting the errors of a site once their cause is gone. Without this, a repaired site without
// visitors would look broken for as long as outcomes remembers.

import (
	"maps"
	"slices"
	"time"
)

// settle is how long a host may need to take over new settings. Errors until then are of the old ones.
const settle = 10 * time.Second

// SiteFacts is what matters here about a site.
type SiteFacts struct {
	Settings string // changes with everything that decides whether the site works
	Pools    []string
}

// Recovery compares each look at a host with the one before. It is not safe for use by several goroutines.
type Recovery struct{ hosts map[string]*hostPast }

// hostPast is what was known about a host. It stays while the host is away.
type hostPast struct {
	settings map[string]string // of each site
	gone     map[string]bool   // pools without a server that can be reached
	forgiven map[string]int64  // by site: errors until then do not count. By the clock of the host, as clocks may differ
}

// Forgive clears the mark of sites whose servers are back, or that got other settings, since their last error.
func (r *Recovery) Forgive(samples []Sample, sites map[string]SiteFacts) {
	if r.hosts == nil {
		r.hosts = map[string]*hostPast{}
	}
	for i := range samples {
		s := &samples[i]
		if !s.Engine {
			continue // it says nothing about sites
		}
		was := r.hosts[s.Host]
		if was == nil {
			was = &hostPast{}
		}
		now := was.next(s, sites)
		r.hosts[s.Host] = now
		shared := s.Sites // others may be reading the report of the host
		s.Sites = maps.Clone(shared)
		for id, site := range shared {
			if site.Failing && site.FailedAt > 0 && site.FailedAt <= now.forgiven[id] {
				site.Failing = false
				s.Sites[id] = site
			}
		}
	}
}

func (p *hostPast) next(s *Sample, sites map[string]SiteFacts) *hostPast {
	out := &hostPast{settings: map[string]string{}, gone: map[string]bool{}, forgiven: map[string]int64{}}
	for id, site := range sites {
		until := p.forgiven[id]
		for _, pool := range site.Pools {
			members, reported := s.Pools[pool]
			out.gone[pool] = p.gone[pool]
			if reported {
				// Until somebody answers it stays gone, also if its servers are only being looked up again.
				out.gone[pool] = unreachable(members) || (p.gone[pool] && !answers(members))
			}
			if p.gone[pool] && !out.gone[pool] {
				until = max(until, s.At)
			}
		}
		if before, known := p.settings[id]; known && before != site.Settings {
			until = s.At + settle.Milliseconds()
		}
		out.settings[id], out.forgiven[id] = site.Settings, until
	}
	return out
}

// unreachable: every server fails its check or is turned off. One that is only left out for its errors can be reached.
func unreachable(members []Member) bool {
	return !slices.ContainsFunc(members, func(m Member) bool { return m.Fault == nil && m.State != Offline })
}

func answers(members []Member) bool {
	return slices.ContainsFunc(members, func(m Member) bool { return m.State == Healthy || m.State == Draining })
}
