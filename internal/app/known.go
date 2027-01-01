package app

// What other hosts may speak about. F12 remembers figures and events for each site, so a host that was taken over could fill
// the memory of the control host with sites that do not exist.

import (
	"context"
	"log/slog"
	"maps"
	"slices"

	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// keep drops what does not exist from samples. It changes copies, because the report of a host is still in use elsewhere.
func (f *facts) keep(samples []live.Sample) {
	for i := range samples {
		s := &samples[i]
		s.Sites, s.Pools = maps.Clone(s.Sites), maps.Clone(s.Pools)
		maps.DeleteFunc(s.Sites, func(id string, _ live.Site) bool { _, ok := f.sites[id]; return !ok })
		maps.DeleteFunc(s.Pools, func(id string, _ []live.Member) bool { return !f.pools[id] })
	}
}

// knownSites asks the running settings, and then the draft: while hosts try new settings, a new site is only there.
func knownSites(ctl *control.Controller, st *store.Store) func(context.Context) func(string) bool {
	return func(ctx context.Context) func(string) bool {
		snapshot, _ := ctl.Active()
		var draft *model.Config
		return func(id string) bool {
			if hasSite(snapshot.Config, id) {
				return true
			}
			if draft == nil { // at most once for all events of a message
				var err error
				if draft, err = st.Draft(ctx); err != nil {
					slog.Warn("look up a site that a host speaks about", "err", err)
					draft = &model.Config{}
				}
			}
			return hasSite(draft, id)
		}
	}
}

func hasSite(c *model.Config, id string) bool {
	return slices.ContainsFunc(c.Sites, func(s model.Site) bool { return s.ID == id })
}
