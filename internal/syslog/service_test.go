package syslog

import (
	"crypto/tls"
	"encoding/pem"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

// A connection that breaks is the one case where something comes twice.
func TestNothingIsLostOrDoubled(t *testing.T) {
	t.Parallel()
	st, ctx := open(t), t.Context()
	news := func(code string) { st.AddNews(ctx, store.Incident{Code: code, Kind: "system", Message: code}) }
	news("BEFORE")
	l := serve(t, listen(t, "127.0.0.1:0"), RFC5424)
	s, stop := begin(t, st)
	s.use(t, func(n *Settings) { n.Port = l.port() })
	news("FIRST")
	l.next(t, "FIRST") // not what was there before it was turned on
	id, err := st.StartIncident(ctx, store.Incident{Code: "SITE_DOWN", Severity: "critical", Kind: "sites", Name: "Shop", Message: "Shop is down.", Started: 5})
	if err != nil {
		t.Fatal(err)
	}
	l.next(t, `state="started"`)
	stop()
	if err := st.EndIncident(ctx, id, 9); err != nil {
		t.Fatal(err)
	}
	if err := st.Audit(ctx, "nico", "192.0.2.7", "published", "settings"); err != nil {
		t.Fatal(err)
	}
	s, stop = begin(t, st) // a restart, or another control host
	defer stop()
	l.next(t, `state="over"`)
	l.next(t, `user="nico" ip="192.0.2.7" action="published" target="settings"`)
	l.quiet(t)

	// The server goes away and comes back at the same address.
	address := l.Addr().String()
	l.Close()
	for len(l.conns) > 0 {
		(<-l.conns).Close()
	}
	time.Sleep(100 * time.Millisecond)
	if err := st.AddLocalAttacks(ctx, []attack.Event{{At: time.Now().UnixMilli(), Site: "s1", Client: "192.0.2.9", Blocked: true}}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if _, status := s.Current(); status.Problem != "" {
			break
		} else if time.Now().After(end) {
			t.Fatal("the outage is not noticed")
		}
	}
	l = serve(t, listen(t, address), RFC5424)
	l.next(t, `state="over"`) // again, as nobody knows whether it had arrived
	l.next(t, `user="nico"`)
	l.next(t, `site="Shop"`)
	l.quiet(t)
	if _, status := s.Current(); status.Problem != "" || status.Dropped != 0 || status.Sent != 5 {
		t.Errorf("%+v", status)
	}
}

func TestOnlyWhatWasChosen(t *testing.T) {
	t.Parallel()
	st, ctx := open(t), t.Context()
	l := serve(t, listen(t, "127.0.0.1:0"), JSON)
	s, stop := begin(t, st)
	defer stop()
	request := access.Request{Client: "192.0.2.1", Host: "X.test:8443", Method: "GET", Path: "/", Status: 200}
	s.use(t, func(n *Settings) { n.Port, n.Format, n.Events, n.Audit = l.port(), JSON, false, false })
	st.AddNews(ctx, store.Incident{Code: "NEWS"})
	s.Local().Add(0, request)
	l.quiet(t)
	s.use(t, func(n *Settings) { n.Port, n.Format, n.Requests = l.port(), JSON, true })
	s.Remote("edge", link.Requests{Requests: []access.Request{request}, Dropped: 3})
	l.next(t, `"node":"edge"`)
	s.Local().Add(0, request)
	l.next(t, `"site":"Shop"`)
	if _, status := s.Current(); status.Dropped != 3 {
		t.Errorf("%+v", status)
	}
}

func TestTheServerHasToProveItself(t *testing.T) {
	t.Parallel()
	web := httptest.NewTLSServer(nil) // for its certificate
	defer web.Close()
	l := serve(t, tls.NewListener(listen(t, "127.0.0.1:0"), &tls.Config{Certificates: web.TLS.Certificates}), RFC5424)
	s, stop := begin(t, open(t))
	defer stop()
	with := defaults()
	with.Host, with.Port, with.Protocol = "127.0.0.1", l.port(), TLS
	if err := s.Test(t.Context(), with); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Errorf("an unknown authority: %v", err)
	}
	with.CAPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: web.Certificate().Raw}))
	if err := s.Test(t.Context(), with); err != nil {
		t.Error(err)
	}
	l.next(t, "F12 can reach this server")
}

func TestUDP(t *testing.T) {
	t.Parallel()
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s, stop := begin(t, open(t))
	defer stop()
	with := defaults()
	with.Host, with.Port = "127.0.0.1", c.LocalAddr().(*net.UDPAddr).Port
	if err := s.Test(t.Context(), with); err != nil {
		t.Error(err)
	}
	buf := make([]byte, 2000)
	if n, _, err := c.ReadFrom(buf); err != nil || !strings.HasPrefix(string(buf[:n]), "<134>1 ") {
		t.Errorf("%s %v", buf[:n], err)
	}
	c.Close()
	if err := s.Test(t.Context(), with); err == nil {
		t.Error("a port where nobody listens passes")
	}
}
