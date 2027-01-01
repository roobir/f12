package e2e

// Servers that wait until the others fail, and requests in the forms meant for a proxy.

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
)

func TestAHealthyStandbyTakesOver(t *testing.T) {
	r := start(t)
	var sick atomic.Bool
	server := func(name string, fails bool) model.Member {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if fails && sick.Load() {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			fmt.Fprint(w, name+" ")
		}))
		t.Cleanup(s.Close)
		return member(t, s)
	}
	main, standby := server("main", true), server("standby", false)
	standby.Group = 1
	p := pool("p", main, standby)
	p.MonitorID = "m"
	r.put("monitors", "m", model.Monitor{ID: "m", Name: "m", Kind: "http", Path: "/", Interval: 1, Timeout: 1, Rise: 1, Fall: 1})
	r.put("pools", "p", p)
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	all := func(want string) func() bool {
		return func() bool {
			for range 20 {
				if r.who("x.test") != want {
					return false
				}
			}
			return true
		}
	}
	r.eventually("the main server in use", all("main"))
	sick.Store(true)
	r.eventually("the standby in use", all("standby"))
	sick.Store(false)
	r.eventually("the main server back", all("main"))
}

func TestRequestsForAProxy(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("pools", "q", pool("q", member(t, named(t, "b"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.put("sites", "u", site("u", "y.test", "q"))
	r.commit()
	for line, want := range map[string]string{
		"GET https://x.test/ HTTP/1.1\r\nHost: x.test":     "200 a",
		"GET https://x.test/ HTTP/1.1\r\nHost: y.test":     "200 a", // the address counts, as the standard says
		"GET https://y.test/ HTTP/1.1\r\nHost: x.test":     "200 b",
		"GET http://127.0.0.1:22/ HTTP/1.1\r\nHost: a":     "404",
		"CONNECT 127.0.0.1:22 HTTP/1.1\r\nHost: 127.0.0.1": "404",
		"CONNECT x.test:443 HTTP/1.1\r\nHost: x.test:443":  "4",
	} {
		c, err := tls.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(r.https)), &tls.Config{InsecureSkipVerify: true, ServerName: "x.test", NextProtos: []string{"http/1.1"}})
		if err != nil {
			t.Fatal(err)
		}
		_ = c.SetDeadline(time.Now().Add(2 * time.Second))
		_, _ = io.WriteString(c, line+"\r\nConnection: close\r\n\r\n")
		res, err := http.ReadResponse(bufio.NewReader(c), nil)
		if err != nil {
			t.Errorf("%q: %v", line, err)
			continue
		}
		body, _ := io.ReadAll(res.Body)
		c.Close()
		if got := strconv.Itoa(res.StatusCode) + " " + string(body); !strings.HasPrefix(got, want) {
			t.Errorf("%q: %.60q instead of %s", line, got, want)
		}
	}
}
