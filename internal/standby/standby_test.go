package standby

// Following the administrator's choice, with a stand-in for Envoy.

import (
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
)

func TestSetAndReport(t *testing.T) {
	dir, err := os.MkdirTemp("", "f12") // a socket path has to be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	h, calls, away := Host{AdminSocket: filepath.Join(dir, "s"), Shared: netip.MustParseAddr("127.0.0.1")}, 0, false
	if up, _, _ := h.Report(t.Context()); up {
		t.Error("nothing runs yet")
	}
	h.Set(t.Context(), true) // must not fail without Envoy
	l, err := net.Listen("unix", h.AdminSocket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path != "/ready":
			calls, away = calls+1, r.URL.Path == "/healthcheck/fail"
		case away:
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, "DRAINING\n")
		default:
			_, _ = io.WriteString(w, "LIVE\n")
		}
	})}
	go server.Serve(l)
	t.Cleanup(func() { server.Close() })
	for _, want := range []bool{true, true, false, false} {
		h.Set(t.Context(), want)
		if up, got, shared := h.Report(t.Context()); !up || got != want || shared == nil || !shared.Here {
			t.Errorf("asked for %v: up %v, away %v, shared %+v", want, up, got, shared)
		}
	}
	if calls != 2 {
		t.Errorf("Envoy was told %d times", calls)
	}
	h.Shared = netip.MustParseAddr("192.0.2.200")
	if _, _, shared := h.Report(t.Context()); shared.Here {
		t.Error("this machine does not have the address")
	}
}
