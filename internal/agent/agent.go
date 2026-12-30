// Package agent runs beside Envoy on a host that only carries traffic. It fetches the settings
// from the control host and serves them to Envoy, so Envoy keeps working, and can even restart,
// while the control host is away. An encrypted copy of the settings lets this host restart in that time.
package agent

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/blocklist"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/standby"
	"github.com/roobir/f12/internal/waf/attack"
	"github.com/roobir/f12/internal/xds"
)

// Options describe this host.
type Options struct {
	DataDir  string
	Copy     *Copy  // of the settings; it may be nil
	RulesDir string // for firewall rules; settings name it, so it is the same on every host
	Machine  standby.Host
	HTTPS    string // where to reach the proxy of this host as a visitor would
	Node     string // Envoy's name on the xDS connection
	Version  string
	Engine   string
	// Code reads the join code, if there is one. It is asked again on every attempt, because the
	// code beside a control host changes.
	Code func() (string, error)
	// Attacks holds what the attack filter on this host found; it may be nil.
	Attacks *attack.Buffer
	// Blocklist gets the blocked addresses; it may be nil.
	Blocklist *blocklist.Keeper
	// Requests has what visitors asked for, while the settings make the proxy report it.
	Requests *access.Buffer
	// Updates installs versions from the control host; nil leaves that to the container image.
	Updates *Updates
	// Base is the helper that updates the system of this host, if there is one.
	Base base.Client
}

// Agent keeps one host connected.
type Agent struct {
	opt   Options
	id    *identity
	proxy *proxy

	started  time.Time
	meter    *machine.Meter
	updating updating
}

var errExpired = errors.New("this host was away for so long that its certificate expired; check its clock, or join again with a new code")

const (
	firstRetry, lastRetry = time.Second, 15 * time.Second
	joinRetry             = 5 * time.Second
	shutOutRetry          = 30 * time.Second
)

// New reads the identity of this host.
func New(opt Options, x *xds.Server) (*Agent, error) {
	id, err := load(opt.DataDir)
	if err != nil {
		return nil, err
	}
	return &Agent{opt: opt, id: id, proxy: newProxy(x, opt.Node, opt.RulesDir, opt.Copy), started: time.Now(), meter: machine.New(opt.DataDir)}, nil
}

// Run connects, and reconnects, until ctx ends. Problems are logged, never fatal: traffic flows
// with the last settings.
func (a *Agent) Run(ctx context.Context) error {
	var watching sync.WaitGroup
	watching.Go(func() { a.proxy.watch(ctx) })
	defer watching.Wait()
	a.restore(ctx)
	problems := &problemLog{}
	for ctx.Err() == nil {
		err := a.connect(ctx)
		if err == nil || ctx.Err() != nil {
			continue
		}
		problems.note(err)
		if errors.Is(err, errShutOut) {
			sleep(ctx, shutOutRetry)
		} else {
			sleep(ctx, joinRetry)
		}
	}
	return nil
}

// connect joins if necessary and then stays connected until the control host shuts this one out.
// It returns nil when there is a new identity to connect with.
func (a *Agent) connect(ctx context.Context) error {
	if a.id == nil {
		return a.join(ctx)
	}
	reason := errExpired
	if !a.id.expired() {
		if reason = a.stay(ctx); !errors.Is(reason, errShutOut) {
			return reason
		}
		a.opt.Copy.drop()
	}
	if !a.hasUnusedCode() {
		return reason
	}
	if err := a.join(ctx); err != nil {
		return errors.Join(reason, err)
	}
	return nil
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
