package app

// What the figures of the hosts need to know from the settings that are live.

import (
	"encoding/json"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
)

type facts struct {
	from     *model.Config
	checked  map[string]bool          // pools whose servers are watched in any way
	monitors map[string]model.Monitor // by pool
	sites    map[string]live.SiteFacts
	pools    map[string]bool // that exist
	recovery live.Recovery
}

// learn does nothing while the settings are the same, as somebody may be looking every second.
func (f *facts) learn(c *model.Config) {
	if f.from == c {
		return
	}
	f.from, f.checked, f.monitors, f.sites = c, map[string]bool{}, map[string]model.Monitor{}, map[string]live.SiteFacts{}
	f.pools = map[string]bool{}
	monitors, pools := map[string]model.Monitor{}, map[string]model.Pool{}
	for _, m := range c.Monitors {
		monitors[m.ID] = m
	}
	for _, p := range c.Backends() {
		f.pools[p.ID] = true
	}
	for _, p := range c.Pools {
		pools[p.ID] = p
		f.checked[p.ID] = p.MonitorID != "" || p.Outlier.Enabled
		if m, ok := monitors[p.MonitorID]; ok {
			f.monitors[p.ID] = m
		}
	}
	rewrites := map[string]model.RewriteProfile{}
	for _, r := range c.Rewrites {
		rewrites[r.ID] = r
	}
	for _, s := range c.Sites {
		out, parts := live.SiteFacts{}, []any{s, rewrites[s.RewriteID]}
		for _, id := range s.Pools() {
			if p, ok := pools[id]; ok {
				out.Pools, parts = append(out.Pools, id), append(parts, p, f.monitors[id])
			}
		}
		raw, _ := json.Marshal(parts) // plain values, which cannot fail
		out.Settings = string(raw)
		f.sites[s.ID] = out
	}
}
