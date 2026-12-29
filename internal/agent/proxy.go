package agent

// Handing settings to the Envoy on this host.

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/roobir/f12/internal/compile"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/resolver"
	"github.com/roobir/f12/internal/xds"
)

const (
	confirmWithin = 8 * time.Second // less than the control host waits when publishing
	resolveEvery  = 10 * time.Second
)

// proxy hands settings to the Envoy on this host and remembers its verdict.
type proxy struct {
	xds      *xds.Server
	node     string
	rules    string // directory with firewall rules
	copy     *Copy
	resolver *resolver.Resolver
	judged   chan struct{} // a new verdict is ready to report

	pushing sync.Mutex // one change at a time
	good    *settings  // what Envoy runs, or will run once it is up
	before  *settings  // the way back while good has not been confirmed

	mu      sync.Mutex
	verdict link.Report // only Config, Problem and Waiting
}

func newProxy(x *xds.Server, node, rules string, c *Copy) *proxy {
	return &proxy{xds: x, node: node, rules: rules, copy: c, resolver: resolver.New(), judged: make(chan struct{}, 1)}
}

// received is the version of the newest settings, good or bad.
func (p *proxy) received() string { return p.report().Config }

func (p *proxy) report() link.Report {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.verdict
}

func (p *proxy) judge(version string, err error) {
	r := link.Report{Config: version}
	if errors.Is(err, xds.ErrUnconfirmed) {
		r.Waiting = true
	} else if err != nil {
		r.Problem = strings.TrimPrefix(err.Error(), xds.ErrRejected.Error()+": ") // the control host says this itself
		slog.Error("new settings were refused; the previous ones stay", "err", err)
	}
	p.mu.Lock()
	p.verdict = r
	p.mu.Unlock()
	select {
	case p.judged <- struct{}{}:
	default: // the next report has it anyway
	}
}

// apply gives new settings to Envoy. An error means that the control host was lost on the way, and
// that the same settings should be tried again.
func (p *proxy) apply(ctx context.Context, version string, body []byte, get source) error {
	p.pushing.Lock()
	defer p.pushing.Unlock()
	out, pools, err := compile.Unmarshal(body)
	if err != nil {
		p.judge(version, err)
		return nil
	}
	if lost, err := bring(ctx, p.rules, out.Rules, get); lost {
		return err
	} else if err != nil {
		p.judge(version, err)
		return nil
	}
	if err := p.place(out.Schemas); err != nil {
		p.judge(version, err)
		return nil
	}
	next := &settings{version, body, out, pools}
	err = p.push(ctx, next, confirmWithin)
	if err == nil || errors.Is(err, xds.ErrUnconfirmed) {
		p.before, p.good = p.good, next
		p.tidy()
	}
	if err == nil {
		p.copy.save(next)
	}
	if ctx.Err() == nil {
		p.judge(version, err)
	}
	return nil
}

func (p *proxy) push(ctx context.Context, s *settings, limit time.Duration) error {
	addresses, _ := p.resolver.Resolve(ctx, resolver.Names(s.pools))
	s.out.Endpoints = compile.Endpoints(s.pools, addresses)
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return p.xds.Push(ctx, p.node, s.out)
}

// watch follows backends that move, and asks for verdicts that are still missing.
func (p *proxy) watch(ctx context.Context) {
	for ctx.Err() == nil {
		sleep(ctx, resolveEvery)
		p.refresh(ctx)
	}
}

func (p *proxy) refresh(ctx context.Context) {
	p.pushing.Lock()
	defer p.pushing.Unlock()
	if p.good == nil {
		return
	}
	if _, moved := p.resolver.Resolve(ctx, resolver.Names(p.good.pools)); moved {
		if err := p.push(ctx, p.good, confirmWithin); err != nil {
			slog.Warn("the proxy has not taken over the new addresses of backends yet", "err", err)
		}
	}
	if r := p.report(); r.Waiting {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err := p.xds.Confirm(ctx, p.node, p.good.out); !errors.Is(err, xds.ErrUnconfirmed) {
			p.judge(r.Config, err)
			if err == nil {
				p.copy.save(p.good)
			} else if p.before != nil {
				p.good = p.before
				_ = p.push(ctx, p.good, time.Millisecond) // Envoy still runs these
			}
		}
	}
}
