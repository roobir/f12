package app

// The parts of F12 that only matter with more than one host.

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/agent"
	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/served"
	"github.com/roobir/f12/internal/standby"
	"github.com/roobir/f12/internal/xds"
)

// serveHosts opens the port for other hosts.
func (c Config) serveHosts(ctx context.Context, g *errgroup.Group, fleet *hosts.Service, ctl *control.Controller, hub *live.Hub) error {
	fleet.Watched, fleet.BinDir = hub.Watched, c.binDir()
	fleet.Joined = func(ctx context.Context) {
		if err := ctl.Refresh(ctx); err != nil { // the host may be the first of its group
			slog.Error("prepare settings for a new host", "err", err)
		}
	}
	l, err := c.listen(ctx, c.HostsPort)
	if err != nil {
		return err
	}
	serveHTTP(ctx, g, tls.NewListener(l, fleet.TLS()), fleet.Handler())
	if c.JoinDir != "" {
		g.Go(func() error { fleet.AdmitNeighbour(ctx, c.JoinDir, c.JoinAddress); return nil })
	}
	return nil
}

func (c Config) machine() standby.Host {
	return standby.Host{AdminSocket: engine.AdminSocket(c.RunDir), Shared: c.SharedAddress}
}

// followStandby does for the proxy in this container what agents do for theirs.
func (c Config) followStandby(ctx context.Context, fleet *hosts.Service) error {
	for {
		c.machine().Set(ctx, fleet.OnStandby(hosts.Local))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Second):
		}
	}
}

// samples measures all hosts, including this one if it carries traffic.
func (c Config) samples(fleet *hosts.Service, ctl *control.Controller) func(context.Context) live.Sample {
	local, known := live.NewSampler(engine.AdminSocket(c.RunDir)), &facts{}
	return func(ctx context.Context) live.Sample {
		all, missing := fleet.Samples()
		if c.Mode != ModeControl {
			all = append(all, local.Sample(ctx))
		}
		snapshot, _ := ctl.Active()
		known.learn(snapshot.Config)
		known.recovery.Forgive(all, known.sites)
		out := live.Merge(all)
		out.Early = out.Early || missing
		out.MarkUnchecked(func(pool string) bool { return known.checked[pool] })
		out.Explain(func(pool string) (model.Monitor, bool) { m, ok := known.monitors[pool]; return m, ok })
		return out
	}
}

// Agent runs the part of F12 that belongs beside the proxy on a host without administration.
func Agent(ctx context.Context, c Config) error {
	unlock, err := lock(filepath.Join(c.DataDir, "f12.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	g, ctx := errgroup.WithContext(ctx)
	status, err := serveReady(ctx, g, c.RunDir, launcher.StatusStarting)
	if err != nil {
		return err
	}
	x, requests := xds.New(), &access.Buffer{}
	found := c.listenAttacks(ctx, g)
	blocked, err := keepFiles(ctx, g, c.RunDir)
	if err != nil {
		return err
	}
	updates, err := c.updates(ctx)
	if err != nil {
		return err
	}
	a, err := agent.New(agent.Options{DataDir: c.DataDir, Copy: c.settingsCopy(), RulesDir: rulepack.Dir(c.DataDir), Machine: c.machine(), HTTPS: served.Address(c.Bind, c.HTTPSPort), Node: engine.LocalNode,
		Version: release.Current, Engine: c.Engine, Code: c.joinCode, Attacks: found, Blocklist: blocked, Updates: updates, Requests: requests, Base: base.Client{Socket: c.BaseSocket}}, x)
	if err != nil {
		return err
	}
	if err := serveXDS(ctx, g, x, requests, filepath.Join(c.RunDir, engine.XDSSocket)); err != nil {
		return err
	}
	g.Go(func() error { return a.Run(ctx) })
	status.Store(launcher.StatusReady) // not "connected": an outage elsewhere is no fault of this version
	return g.Wait()
}

// settingsCopy goes on without a copy if there is no usable key: traffic matters more.
func (c Config) settingsCopy() *agent.Copy {
	if c.ForgetSettings {
		return agent.NewCopy(c.DataDir, nil)
	}
	box, err := c.Key.Box()
	if err != nil {
		slog.Warn("this host keeps no copy of its settings, so it needs the control host to restart", "err", err)
		return nil
	}
	return agent.NewCopy(c.DataDir, box)
}

func (c Config) joinCode() (string, error) {
	switch {
	case c.JoinCode != "" && c.JoinCodeFile != "":
		return "", errors.New("set F12_JOIN_CODE or F12_JOIN_CODE_FILE, not both")
	case c.JoinCode != "":
		return c.JoinCode, nil
	case c.JoinCodeFile == "":
		return "", errors.New("this host has not joined yet: choose Add host on the control host and set F12_JOIN_CODE to the code")
	}
	raw, err := os.ReadFile(c.JoinCodeFile)
	if errors.Is(err, os.ErrPermission) {
		return "", fmt.Errorf("user ID %d cannot read the join code; change the owner or mode of the file: %w", os.Getuid(), err)
	}
	return string(raw), err
}
