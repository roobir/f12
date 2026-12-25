// Package resolver turns member hostnames into addresses and keeps them fresh. The last good
// answer is kept when DNS fails, so a DNS outage never empties a pool.
package resolver

import (
	"context"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/roobir/f12/internal/model"
)

// Resolver caches addresses by lower-case hostname.
type Resolver struct {
	mu     sync.Mutex
	known  map[string][]netip.Addr
	lookup func(ctx context.Context, host string) ([]netip.Addr, error)
}

// New uses the container's DNS, so Docker service names work.
func New() *Resolver {
	return &Resolver{known: map[string][]netip.Addr{}, lookup: func(ctx context.Context, host string) ([]netip.Addr, error) {
		return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	}}
}

// Names lists the distinct hostnames used by pool members.
func Names(pools []model.Pool) (out []string) {
	for _, p := range pools {
		for _, m := range p.Members {
			if _, err := netip.ParseAddr(m.Address); err != nil {
				out = append(out, strings.ToLower(m.Address))
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Resolve looks up all names in parallel and reports whether any answer changed.
func (r *Resolver) Resolve(ctx context.Context, names []string) (map[string][]netip.Addr, bool) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	var changed bool
	limit := make(chan struct{}, 32)
	for _, name := range names {
		wg.Go(func() {
			limit <- struct{}{}
			defer func() { <-limit }()
			found, err := r.lookup(ctx, name)
			if err != nil || len(found) == 0 {
				slog.Debug("member name did not resolve; keeping the last answer", "name", name, "err", err)
				return
			}
			for i := range found {
				found[i] = found[i].Unmap()
			}
			slices.SortFunc(found, netip.Addr.Compare)
			found = preferIPv4(slices.Compact(found))
			r.mu.Lock()
			defer r.mu.Unlock()
			if !slices.Equal(r.known[name], found) {
				r.known[name], changed = found, true
			}
		})
	}
	wg.Wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string][]netip.Addr, len(names))
	for _, n := range names {
		if a := r.known[n]; len(a) > 0 {
			out[n] = a
		}
	}
	return out, changed
}

// preferIPv4 drops IPv6 answers when IPv4 exists: listing both would count one backend twice
// in health and priority calculations.
func preferIPv4(all []netip.Addr) []netip.Addr {
	v4 := slices.DeleteFunc(slices.Clone(all), func(a netip.Addr) bool { return !a.Is4() })
	if len(v4) > 0 {
		return v4
	}
	return all
}
