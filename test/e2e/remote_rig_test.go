package e2e

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"google.golang.org/grpc"

	"github.com/roobir/f12/internal/agent"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/served"
	"github.com/roobir/f12/internal/standby"
	"github.com/roobir/f12/internal/waf/attack"
	"github.com/roobir/f12/internal/xds"
)

// A control plane for other hosts, and an agent that joins the rig's Envoy to it.

// serveHosts opens the control plane's port for other hosts.
func (r *rig) serveHosts() {
	r.t.Helper()
	r.fleet.Joined = func(ctx context.Context) { r.ctl.Refresh(ctx) }
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(r.hosts)))
	if err != nil {
		r.t.Fatal(err)
	}
	server := &http.Server{Handler: r.fleet.Handler()}
	go server.Serve(tls.NewListener(l, r.fleet.TLS()))
	down := r.controlDown
	r.controlDown = func() { server.Close(); down() }
}

// startAgent joins the rig's Envoy to its control plane.
func (r *rig) startAgent() (stop func()) {
	r.t.Helper()
	code, _, err := hosts.Invite(r.t.Context(), r.store, hosts.Invitation{Name: "edge", Group: model.DefaultGroup,
		Address: net.JoinHostPort("127.0.0.1", strconv.Itoa(r.hosts)), WorksFor: time.Minute})
	if err != nil {
		r.t.Fatal(err)
	}
	return r.runAgent(code)
}

// runAgent starts an agent with the data of this rig. Once it has joined, it needs no code.
func (r *rig) runAgent(code string) (stop func()) {
	r.t.Helper()
	x, g := xds.New(), grpc.NewServer()
	x.Register(context.Background(), g)
	l, err := net.Listen("unix", filepath.Join(r.dir, engine.XDSSocket))
	if err != nil {
		r.t.Fatal(err)
	}
	go g.Serve(l)
	box, err := secrets.New(make([]byte, 32))
	if err != nil {
		r.t.Fatal(err)
	}
	found := &attack.Buffer{}
	a, err := agent.New(agent.Options{DataDir: r.dir, Copy: agent.NewCopy(r.dir, box), RulesDir: filepath.Join(r.dir, "agent-rules"), Machine: standby.Host{AdminSocket: engine.AdminSocket(r.dir)}, HTTPS: served.Address("", r.https), Node: engine.LocalNode, Version: "0.1.0", Engine: "0.1.0",
		Attacks: found, Blocklist: r.keeper(), Code: func() (string, error) { return code, nil }}, x)
	if err != nil {
		r.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go attack.Listen(ctx, filepath.Join(r.dir, attack.Socket), found.Take)
	done := make(chan error)
	go func() { done <- a.Run(ctx) }()
	return func() {
		cancel()
		if err := <-done; err != nil {
			r.t.Error(err)
		}
		g.Stop()
	}
}

func (r *rig) host() hosts.View {
	r.t.Helper()
	list, err := r.fleet.List(context.Background())
	if err != nil {
		r.t.Fatal(err)
	}
	if len(list) != 1 {
		return hosts.View{}
	}
	return list[0]
}

func (r *rig) hostIs(state string) {
	r.t.Helper()
	r.eventually("the host to be "+state, func() bool { h := r.host(); return h.Online && h.EngineUp && h.State == state })
}
