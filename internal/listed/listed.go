// Package listed keeps track of the visitors that CrowdSec lists: which site they wanted, how often, and why they
// are listed. Without it, a visitor who is kept out is only a number.
package listed

import (
	"context"
	"log/slog"
	"net/netip"
	"sync"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/store"
)

const (
	every = 2 * time.Second
	// maxWaiting bounds the memory: so many addresses, sites, hosts and hours between two writes.
	maxWaiting = 5000
	maxPath    = 200
	// maxSkew is how far the clock of another host may be off before F12 uses its own.
	maxSkew = 10 * time.Minute
)

type key struct {
	hour               int64
	site, client, node string
}

// Tracker sums up requests and stores them now and then.
type Tracker struct {
	store *store.Store
	why   func(netip.Addr) (crowdsec.Listing, bool)

	mu      sync.Mutex
	waiting map[key]*store.Listed
}

// New creates a tracker. why knows the reasons of CrowdSec.
func New(st *store.Store, why func(netip.Addr) (crowdsec.Listing, bool)) *Tracker {
	return &Tracker{store: st, why: why, waiting: map[key]*store.Listed{}}
}

// Add takes what a host reports; the control host itself has no name. It ignores requests of visitors that are not listed.
func (t *Tracker) Add(node string, requests []access.Request) {
	now := time.Now()
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, r := range requests {
		address, err := netip.ParseAddr(r.Client)
		if r.Listed == "" || err != nil {
			continue
		}
		r.Client = address.Unmap().String() // one address, one line
		if off := now.Sub(time.UnixMilli(r.At)); off > maxSkew || off < -maxSkew {
			r.At = now.UnixMilli()
		}
		k := key{r.At / time.Hour.Milliseconds(), r.Listed, r.Client, node}
		l := t.waiting[k]
		if l == nil {
			if len(t.waiting) >= maxWaiting {
				continue
			}
			l = &store.Listed{Site: r.Listed, Client: r.Client, Node: node, First: r.At, Last: r.At}
			if w, ok := t.why(address); ok {
				l.Network, l.Origin, l.Scenario = w.Network.String(), w.Origin, w.Scenario
			}
			t.waiting[k] = l
		}
		l.First, l.Last = min(l.First, r.At), max(l.Last, r.At)
		if r.Blocked {
			l.Blocked++
		} else {
			l.Watched++
		}
		path := r.Path
		if len(path) > maxPath {
			path = path[:maxPath]
		}
		l.Requests = append([]store.ListedRequest{{At: r.At, Request: r.Request, Host: r.Host, Method: r.Method, Path: path, Blocked: r.Blocked}},
			l.Requests[:min(len(l.Requests), store.ListedSamples-1)]...)
	}
}

// Run stores what has arrived until ctx ends.
func (t *Tracker) Run(ctx context.Context) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), every)
			defer cancel()
			t.flush(last)
			return
		case <-tick.C:
			t.flush(ctx)
		}
	}
}

func (t *Tracker) flush(ctx context.Context) {
	t.mu.Lock()
	all := make([]store.Listed, 0, len(t.waiting))
	for _, l := range t.waiting {
		all = append(all, *l)
	}
	t.waiting = map[key]*store.Listed{}
	t.mu.Unlock()
	if len(all) == 0 {
		return
	}
	if err := t.store.AddListed(ctx, all); err != nil {
		slog.Warn("requests of listed addresses could not be stored", "err", err)
	}
}
