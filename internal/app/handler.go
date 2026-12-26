package app

import (
	"context"
	"net/http"

	"github.com/roobir/f12/internal/api"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/update"
	"github.com/roobir/f12/web"
)

// launcher returns nil when F12 runs without one, as in development.
func (c Config) launcher() *launcher.Client {
	if !c.Launched {
		return nil
	}
	return launcher.NewClient(c.RunDir)
}

// handler completes the administration interface.
func (c Config) handler(ctx context.Context, s *api.Server, releases *feed.Feed) (http.Handler, error) {
	setup, err := c.firstRunToken(ctx, s.Store)
	if err != nil {
		return nil, err
	}
	keys, err := release.TrustedKeys()
	if err != nil {
		return nil, err
	}
	install, err := c.installation()
	if err != nil {
		return nil, err
	}
	client := c.launcher()
	engineUp := func(ctx context.Context) bool { return engine.Ready(ctx, engine.AdminSocket(c.RunDir)) }
	if c.Mode == ModeControl {
		engineUp = func(context.Context) bool { return s.Hosts.EngineUp() }
	}
	s.Launcher, s.Setup, s.Web, s.LocalEngine, s.EngineUp = client, setup, web.Files(), c.Mode != ModeControl, engineUp
	if c.Database.URL != "" {
		s.UpdatesOff = "With PostgreSQL, F12 is updated by starting a new container image on one control host after the other."
	}
	s.Updater = update.New(releases, c.binDir(), keys, install, client)
	return s.Handler(), nil //nolint:contextcheck // handlers use the context of each request
}
