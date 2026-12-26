package app

// What the event log needs to know for its news.

import (
	"context"
	"log/slog"
	"sync"

	"github.com/roobir/f12/internal/api"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/watch"
)

// tellNews writes the news, and looks for new versions once a day.
func (c Config) tellNews(s *api.Server) func(context.Context) {
	d := c.diary(s)
	return func(ctx context.Context) {
		var daily sync.WaitGroup
		daily.Go(func() { s.Updater.Daily(ctx, looks(s.Store), d.NewVersion) })
		d.Run(ctx)
		daily.Wait()
	}
}

func (c Config) diary(s *api.Server) *watch.Diary {
	fleet := s.Hosts
	d := &watch.Diary{Store: s.Store, Hosts: fleet, Launcher: s.Launcher, CrowdSec: func() bool { return s.CrowdSec.Status().On },
		Settings: func() *store.Snapshot { active, _ := s.Control.Active(); return active }}
	if c.Mode != ModeControl {
		d.Self = func(ctx context.Context) hosts.View {
			v := hosts.View{Host: store.Host{ID: hosts.Local, Version: release.Current}, Local: true, Online: true, Standby: fleet.OnStandby(hosts.Local)}
			v.EngineUp, v.Away, v.Shared = c.machine().Report(ctx)
			return v
		}
	}
	return d
}

// looks reports whether F12 may look for new versions by itself.
func looks(st *store.Store) func(context.Context) bool {
	return func(ctx context.Context) bool {
		on, err := st.LooksForUpdates(ctx)
		if err != nil {
			slog.Error("could not read whether to look for updates", "err", err)
		}
		return err == nil && on
	}
}
