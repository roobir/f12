package app

import (
	"github.com/roobir/f12/internal/history"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/store"
)

// keepHistory lets a recorder hear of everything that belongs in the figures over time.
func keepHistory(st *store.Store, hub *live.Hub, fleet *hosts.Service, meter *machine.Meter) *history.Recorder {
	r := history.New(st, func() map[string]machine.Health {
		all := fleet.Machines()
		all[hosts.Local] = meter.Health()
		return all
	})
	hub.Keep, st.Blocked = r.Add, r.Block
	return r
}
