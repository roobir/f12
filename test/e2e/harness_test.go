// Package e2e drives a real Envoy through F12's control plane. Set F12_ENVOY to an Envoy binary;
// without it these tests are skipped.
package e2e

import (
	"context"
	"crypto/ed25519"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/control"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rules"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
)

type rig struct {
	t           *testing.T
	dir         string
	store       *store.Store
	ctl         *control.Controller
	engine      *engine.Engine
	fleet       *hosts.Service
	rules       *rules.Service
	key         ed25519.PrivateKey // signs rule packs
	http, https int
	requests    access.Buffer // what this Envoy reports
	hosts       int           // port for other hosts; 0 when Envoy runs beside the control plane
	controlDown func()
}

var nextID atomic.Int64

// Ports come from below the range from which systems choose ports for outgoing connections, and no
// two tests get the same one. Asking the system for a free port is not enough: once that is closed,
// it can go to another test or to one of many thousand connections.
const firstPort, portsPerProcess = 10_000, 200

var nextPort atomic.Int64

func freePort(t *testing.T) int {
	t.Helper()
	for range portsPerProcess {
		port := firstPort + os.Getpid()%100*portsPerProcess + int(nextPort.Add(1))%portsPerProcess
		l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err != nil {
			continue // another program has it
		}
		l.Close()
		return port
	}
	t.Fatal("no free port")
	return 0
}

func start(t *testing.T) *rig { return startRig(t, false) }

func startRig(t *testing.T, remote bool) *rig {
	t.Parallel()
	envoy := os.Getenv("F12_ENVOY")
	if envoy == "" {
		t.Skip("F12_ENVOY is not set")
	}
	dir, err := os.MkdirTemp("/tmp", "f12e2e") // short: UNIX socket paths are limited to ~100 bytes
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, dir: dir, http: freePort(t), https: freePort(t)}
	if remote {
		r.hosts = freePort(t)
	}
	r.controlUp()
	r.engine = engine.New(engine.Options{Envoy: envoy, ModuleDir: os.Getenv("F12_MODULES"), RunDir: dir, XDSSocket: filepath.Join(dir, engine.XDSSocket),
		Node: engine.LocalNode, BaseID: os.Getpid()%20000*10 + int(nextID.Add(1)), Concurrency: 2, Drain: 2 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- r.engine.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		r.controlDown()
		os.RemoveAll(dir)
	})
	if remote { // ready once an agent brings it settings
		return r
	}
	r.eventually("Envoy ready", func() bool { return engine.Ready(context.Background(), r.engine.AdminSocket()) })
	return r
}

// controlUp starts a control plane on the rig's database, as a freshly started f12 does.
func (r *rig) controlUp() {
	r.t.Helper()
	box, err := secrets.KeySource{Generated: filepath.Join(r.dir, "secrets.key")}.Box()
	if err != nil {
		r.t.Fatal(err)
	}
	if r.store, err = store.Open(context.Background(), r.dir, box); err != nil {
		r.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	x, g := r.serve(ctx)
	if r.fleet, err = hosts.New(ctx, r.store); err != nil {
		r.t.Fatal(err)
	}
	r.ctl = control.New(r.store, x, r.fleet, control.Options{Local: r.hosts == 0, Bind: "127.0.0.1", HTTPPort: r.http, HTTPSPort: r.https,
		Blocklist: blocklist.File(r.dir), Roots: r.trusted(), HealthLog: engine.HealthLog(r.dir), WAF: r.openRules()})
	r.rules.Control = r.ctl
	r.put("settings", store.SettingsID, model.Settings{TrustedProxies: []string{}, PublicHTTPSPort: r.https, HTTP3: true})
	if err := r.ctl.Restore(context.Background()); err != nil {
		r.t.Fatal(err)
	}
	st := r.store
	r.controlDown = func() { cancel(); g.Stop(); st.Close() }
	if r.hosts > 0 {
		r.serveHosts()
		return
	}
	l, err := net.Listen("unix", filepath.Join(r.dir, engine.XDSSocket))
	if err != nil {
		r.t.Fatal(err)
	}
	go g.Serve(l)
}

func (r *rig) eventually(what string, ok func() bool) {
	r.t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if ok() {
			return
		}
	}
	r.t.Fatalf("timed out waiting for: %s", what)
}
