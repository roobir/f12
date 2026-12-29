package api

// Whose address counts behind a proxy.

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	for _, c := range []struct{ name, peer, header, want string }{
		{"direct", "203.0.113.5:4000", "", "203.0.113.5"},
		{"a visitor cannot choose an address", "203.0.113.5:4000", "198.51.100.1", "203.0.113.5"},
		{"through the proxy beside F12", "127.0.0.1:4000", "198.51.100.1", "198.51.100.1"},
		{"through an address of this machine", "192.0.2.10:4000", "198.51.100.1", "198.51.100.1"},
		{"only the nearest entry counts", "127.0.0.1:4000", "10.0.0.1, 198.51.100.1", "198.51.100.1"},
		{"nonsense", "127.0.0.1:4000", "me", "127.0.0.1"},
		{"IPv6", "[::1]:4000", "2001:db8::1", "2001:db8::1"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = c.peer
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 8443}))
		if c.header != "" {
			r.Header.Set("X-Forwarded-For", c.header)
		}
		if got := clientIP(r); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestAttemptsOfOneLineCountTogether(t *testing.T) {
	key := func(peer string) string {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = peer
		return limitKey(r)
	}
	if key("[2001:db8:1:2::1]:1") != key("[2001:db8:1:2:ffff::9]:2") || key("[2001:db8:1:2::1]:1") == key("[2001:db8:1:3::1]:1") {
		t.Error("IPv6 does not count by network")
	}
	if key("203.0.113.5:1") == key("203.0.113.6:1") {
		t.Error("IPv4 does not count by address")
	}
}
