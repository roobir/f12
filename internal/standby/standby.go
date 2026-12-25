// Package standby moves visitors away from this host without stopping it. The health check on port 8183 then
// fails, so whatever chooses between hosts takes another one: Keepalived with a shared address, or a load balancer.
package standby

import (
	"context"
	"log/slog"
	"net"
	"net/netip"

	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/link"
)

// Host is the machine that F12 runs on.
type Host struct {
	AdminSocket string     // Envoy's
	Shared      netip.Addr // the address it shares with another host, if any
}

// Report says what is true now. It returns nil for a shared address if there is none.
func (h Host) Report(ctx context.Context) (up, away bool, shared *link.Shared) {
	up, away = engine.State(ctx, h.AdminSocket)
	if h.Shared.IsValid() {
		shared = &link.Shared{Address: h.Shared.String(), Here: h.holds()}
	}
	return up, away, shared
}

// Set follows what the administrator chose. A new Envoy starts without it, so this is asked again and again.
func (h Host) Set(ctx context.Context, on bool) {
	up, away := engine.State(ctx, h.AdminSocket)
	if !up || away == on {
		return
	}
	if err := engine.Standby(ctx, h.AdminSocket, on); err != nil {
		slog.Error("change whether this host is on standby", "standby", on, "err", err)
		return
	}
	slog.Info("changed whether this host is on standby", "standby", on)
}

// holds looks at the network interfaces, because Keepalived adds the address to one of them.
func (h Host) holds() bool {
	list, err := net.InterfaceAddrs()
	if err != nil {
		slog.Error("read the addresses of this host", "err", err)
		return false
	}
	for _, a := range list {
		if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr() == h.Shared {
			return true
		}
	}
	return false
}
