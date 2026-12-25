package e2e

// Sites where F12 does not look inside: plain TCP and TLS passthrough.

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
)

// greeter answers one line and closes, like many plain TCP protocols do.
func greeter(t *testing.T) model.Member {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				line, _ := bufio.NewReader(c).ReadString('\n')
				fmt.Fprint(c, "hello "+line)
			}()
		}
	}()
	return model.Member{Address: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, Weight: 1, State: model.MemberEnabled}
}

func greet(port int) string {
	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
	if err != nil {
		return ""
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintln(c, "you")
	out, _ := io.ReadAll(c)
	return string(out)
}

func TestTCPSite(t *testing.T) {
	r := start(t)
	open, closed := freePort(t), freePort(t)
	tcp := func(id string, port int, from ...string) {
		r.put("sites", id, model.Site{ID: id, Name: id, Enabled: true, Kind: model.KindTCP, Port: port, PoolID: "p", AllowFrom: from})
	}
	r.put("pools", "p", pool("p", greeter(t)))
	tcp("open", open)
	tcp("closed", closed, "192.0.2.0/24")
	r.commit()
	r.eventually("an answer over TCP", func() bool { return greet(open) == "hello you\n" })
	if got := greet(closed); got != "" {
		t.Errorf("a network that is not allowed got %q", got)
	}
}

func TestPassthroughKeepsTheCertificateOfTheBackend(t *testing.T) {
	r := start(t)
	backend := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "end to end") }))
	t.Cleanup(backend.Close)
	r.put("pools", "tls", pool("tls", member(t, backend)))
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	through := site("through", "*.pass.test", "tls")
	through.Kind = model.KindPassthrough
	r.put("sites", "through", through)
	r.put("sites", "s", site("s", "own.pass.test", "p")) // under the wildcard, but served by F12
	r.commit()
	res, body := r.get(r.url("app.pass.test", "/"))
	if body != "end to end" || !res.TLS.PeerCertificates[0].Equal(backend.Certificate()) {
		t.Errorf("passthrough: %q from %s", body, res.TLS.PeerCertificates[0].Subject)
	}
	if res, body := r.get(r.url("own.pass.test", "/")); !strings.HasPrefix(body, "a ") || res.TLS.PeerCertificates[0].Equal(backend.Certificate()) {
		t.Errorf("a site under the wildcard: %q", body)
	}
}
