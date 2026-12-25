package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/app"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
)

// Where the image keeps its parts.
const (
	imageBinary = "/usr/local/lib/f12/f12"
	moduleDir   = "/usr/local/lib/f12/modules"
	envoyBinary = engine.DefaultBinary
	drainFor    = 15 * time.Second
)

type config struct {
	withEngine bool // a control host without traffic has no Envoy
	launcher   launcher.Options
	engine     engine.Options
}

func env(name, otherwise string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return otherwise
}

func fromEnv() (*config, error) {
	dataDir, runDir := env("F12_DATA", "/data"), env("F12_RUN", "/run/f12")
	mode := env(app.ModeVar, app.ModeAIO)
	command, known := map[string]string{app.ModeAIO: "serve", app.ModeControl: "serve", app.ModeData: "agent"}[mode]
	if !known {
		return nil, fmt.Errorf("%s=%s is unknown; use %s, %s or %s", app.ModeVar, mode, app.ModeAIO, app.ModeControl, app.ModeData)
	}
	version, err := release.ParseVersion(release.Current)
	if err != nil {
		return nil, err
	}
	keys, err := release.TrustedKeys()
	if err != nil {
		return nil, err
	}
	bin := filepath.Join(dataDir, "bin")
	off, err := updatesOff(dataDir, len(keys))
	if err != nil {
		return nil, err
	}
	if mode == app.ModeData {
		off = "Hosts that only carry traffic keep the version of their container image."
	}
	delay, err := time.ParseDuration(env("F12_STOP_DELAY", "0s"))
	if err != nil || delay < 0 || delay > time.Minute {
		return nil, errors.New("F12_STOP_DELAY must be between 0s and 60s, such as 5s")
	}
	return &config{withEngine: mode != app.ModeControl,
		launcher: launcher.Options{BinDir: bin, RunDir: runDir, Image: env("F12_BINARY", imageBinary), Args: []string{command},
			Env:     append(os.Environ(), launcher.ImageVar+"="+release.Current, launcher.EngineVar+"="+release.Engine),
			Install: release.Installation{Image: version, Engine: release.Engine, Platform: runtime.GOOS + "/" + runtime.GOARCH},
			Keys:    keys, UpdatesOff: off}.Defaults(),
		engine: engine.Options{Envoy: env("F12_ENVOY", envoyBinary), ModuleDir: env("F12_MODULES", moduleDir), RunDir: runDir,
			XDSSocket: filepath.Join(runDir, engine.XDSSocket), Node: engine.LocalNode, StopDelay: delay, Drain: drainFor},
	}, nil
}

// updatesOff explains why this container keeps the version of its image; empty means updates work.
func updatesOff(dataDir string, keys int) (string, error) {
	disabled, err := strconv.ParseBool(env("F12_DISABLE_SELF_UPDATE", "false"))
	switch {
	case err != nil:
		return "", errors.New("F12_DISABLE_SELF_UPDATE must be true or false")
	case disabled:
		return "Updates from the interface are turned off here. Update the container image instead.", nil
	case keys == 0:
		return "This is a development build without a release key, so it cannot update itself.", nil
	case launcher.MountedNoExec(dataDir):
		return "The data volume is mounted noexec, so updates from the interface are off. Update the container image instead.", nil
	}
	return "", nil
}

// run keeps f12 and Envoy running. On shutdown f12 stops first and Envoy then drains, so a
// configuration change can never arrive half-way through the drain.
func (c *config) run(ctx context.Context) error {
	if err := os.MkdirAll(c.launcher.RunDir, 0o700); err != nil {
		return err
	}
	l, err := launcher.New(c.launcher)
	if err != nil {
		return err
	}
	envoy := engine.New(c.engine)
	restart := envoy.Restart
	if !c.withEngine {
		restart = func() error { return errors.New("the proxy engine runs on other hosts") }
	}
	control, err := launcher.Listen(ctx, filepath.Join(c.launcher.RunDir, launcher.ControlSocket))
	if err != nil {
		return err
	}
	server := &http.Server{Handler: l.Handler(restart), ReadHeaderTimeout: 5 * time.Second}
	g, ctx := errgroup.WithContext(ctx)
	engineCtx, stopEngine := context.WithCancel(context.WithoutCancel(ctx))
	defer stopEngine()
	if c.withEngine {
		g.Go(func() error { return envoy.Run(engineCtx) })
	}
	g.Go(func() error {
		if err := server.Serve(control); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error {
		defer stopEngine()
		l.Run(ctx)
		return server.Close()
	})
	return g.Wait()
}
