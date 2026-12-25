package e2e

// Publishing: rollback, and versions that Envoy refuses.

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestRollback(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	first, err := r.ctl.Commit(t.Context(), "test", "good")
	if err != nil {
		t.Fatal(err)
	}
	r.put("pools", "p", pool("p", member(t, named(t, "b"))))
	r.commit()
	if got := r.who("x.test"); got != "b" {
		t.Fatalf("reached %s", got)
	}
	if _, err := r.ctl.Rollback(t.Context(), first.Seq, "test"); err != nil {
		t.Fatal(err)
	}
	if got := r.who("x.test"); got != "a" {
		t.Errorf("after rollback reached %s", got)
	}
}

func TestRejectedByEnvoyKeepsServing(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	before, _ := r.ctl.Active()
	// F12 has no list of cipher names; Envoy is the judge.
	r.put("tls", "t", model.TLSProfile{ID: "t", Name: "t", MinVersion: "1.2", Ciphers: []string{"NO-SUCH-CIPHER"}})
	s := site("s", "x.test", "p")
	s.TLSID = "t"
	r.put("sites", "s", s)
	if _, err := r.ctl.Commit(t.Context(), "test", ""); err == nil || !strings.Contains(err.Error(), "NO-SUCH-CIPHER") {
		t.Errorf("commit error: %v", err)
	}
	if after, _ := r.ctl.Active(); after.Seq != before.Seq {
		t.Errorf("snapshot %d became active", after.Seq)
	}
	if got := r.who("x.test"); got != "a" {
		t.Errorf("site broken after a rejected change: %s", got)
	}
}

func TestWebSocketUpgradePasses(t *testing.T) {
	r := start(t)
	ws := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("Upgrade") != "websocket" {
			http.Error(w, "no upgrade", 400)
			return
		}
		conn, buf, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		buf.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
		buf.Flush()
		io.Copy(conn, buf) // echo raw bytes
	}))
	t.Cleanup(ws.Close)
	r.put("pools", "p", pool("p", member(t, ws)))
	r.put("sites", "s", r.guarded(site("s", "x.test", "p")))
	r.commit()
	c := r.client()
	c.Timeout = 0 // a deadline would wrap the body and hide the connection
	c.Transport.(*http.Transport).ForceAttemptHTTP2 = false
	req, _ := http.NewRequest("GET", r.url("x.test", "/ws"), nil)
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	res, err := c.Do(req)
	if err != nil || res.StatusCode != 101 {
		t.Fatal(errors.Join(err, errors.New("no 101")), res)
	}
	conn := res.Body.(io.ReadWriteCloser)
	defer conn.Close()
	conn.Write([]byte("ping"))
	got := make([]byte, 4)
	if _, err := io.ReadFull(conn, got); err != nil || string(got) != "ping" {
		t.Errorf("echo %q %v", got, err)
	}
}
