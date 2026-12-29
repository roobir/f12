package api

// Who sent a request, also when F12 publishes its own interface as one of its sites.

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// clientIP returns the address of the person. A connection from this very machine comes from F12's own
// proxy, which always replaces X-Forwarded-For; without this, one person's failed sign-ins would lock out
// everybody. From anywhere else the header proves nothing.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	if !sameMachine(r, host) {
		return host
	}
	list := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if a, err := netip.ParseAddr(strings.TrimSpace(list[len(list)-1])); err == nil {
		return a.Unmap().String()
	}
	return host
}

// limitKey is what failed attempts count for. One line for IPv6 has at least a /64, so counting single addresses would
// allow billions of attempts.
func limitKey(r *http.Request) string {
	ip := clientIP(r)
	if a, err := netip.ParseAddr(ip); err == nil && a.Unmap().Is6() {
		if network, err := a.WithZone("").Prefix(64); err == nil {
			ip = network.String()
		}
	}
	return "ip " + ip
}

func sameMachine(r *http.Request, host string) bool {
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	if peer.Unmap().IsLoopback() {
		return true
	}
	local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return false
	}
	at, err := netip.ParseAddrPort(local.String())
	return err == nil && at.Addr().Unmap() == peer.Unmap()
}
