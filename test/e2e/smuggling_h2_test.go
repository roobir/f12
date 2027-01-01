package e2e

// size-exception: the two clients and the requests that they send belong together.

// The same over HTTP/2 and HTTP/3, where a request has other ways to say two things: a header that has no meaning there, a line break
// inside a header, or a length that is not the one of the body. The servers get HTTP/1.1, where all of these would count.

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quic-go/qpack"
	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/quicvarint"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

const second = "0\r\n\r\nGET /hidden HTTP/1.1\r\nHost: x.test\r\n\r\n"

// twofold are the headers that say something else than the rest of the request.
var twofold = map[string][][2]string{
	"a shorter length":                 {{"content-length", "5"}},
	"a longer length":                  {{"content-length", "500"}},
	"two lengths":                      {{"content-length", "5"}, {"content-length", strconv.Itoa(len(second))}},
	"chunked":                          {{"transfer-encoding", "chunked"}},
	"chunked and a length":             {{"content-length", strconv.Itoa(len(second))}, {"transfer-encoding", "chunked"}},
	"a line break in a value":          {{"x", "a\r\ntransfer-encoding: chunked"}},
	"a line feed in a value":           {{"x", "a\ntransfer-encoding: chunked"}},
	"a line break in a name":           {{"x: a\r\ntransfer-encoding", "chunked"}},
	"a colon in a name":                {{"transfer-encoding: chunked\r\nx", "a"}},
	"a connection header":              {{"connection", "content-length"}, {"content-length", strconv.Itoa(len(second))}},
	"a request in the path":            {{":path", "/first HTTP/1.1\r\nHost: x.test\r\n\r\nGET /hidden"}},
	"a request in the method":          {{":method", "GET /hidden HTTP/1.1\r\nHost: x.test\r\n\r\nPOST"}},
	"another host than the :authority": {{"host", "x.test\r\nx: y"}},
}

// request returns the headers in the order that they are sent, with those of a case in place of the ordinary ones.
func twofoldRequest(more [][2]string) [][2]string {
	out := [][2]string{{":method", "POST"}, {":scheme", "https"}, {":authority", "x.test"}, {":path", "/first"}}
	for _, m := range more {
		replaced := false
		for i := range out {
			if out[i][0] == m[0] && strings.HasPrefix(m[0], ":") {
				out[i], replaced = m, true
			}
		}
		if !replaced {
			out = append(out, m)
		}
	}
	return out
}

// overHTTP2 and overHTTP3 send one request by hand, as no library would, and wait until the proxy has dealt with it.
func overHTTP2(ctx context.Context, address string, headers [][2]string) error {
	d := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true, ServerName: "x.test", NextProtos: []string{"h2"}}}
	c, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(time.Second))
	var block bytes.Buffer
	e := hpack.NewEncoder(&block)
	for _, h := range headers {
		_ = e.WriteField(hpack.HeaderField{Name: h[0], Value: h[1]})
	}
	_, _ = io.WriteString(c, http2.ClientPreface)
	f := http2.NewFramer(c, c)
	_ = f.WriteSettings()
	_ = f.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: block.Bytes(), EndHeaders: true})
	_ = f.WriteData(1, true, []byte(second))
	for {
		frame, err := f.ReadFrame()
		if err != nil {
			return nil // closed or silent: both are an answer
		}
		if h := frame.Header(); h.StreamID == 1 && (h.Type == http2.FrameRSTStream || h.Flags.Has(http2.FlagDataEndStream)) {
			return nil
		}
	}
}

func overHTTP3(ctx context.Context, address string, headers [][2]string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	c, err := quic.DialAddr(ctx, address, &tls.Config{InsecureSkipVerify: true, ServerName: "x.test", NextProtos: []string{"h3"}}, nil)
	if err != nil {
		return err
	}
	defer c.CloseWithError(0, "")
	control, err := c.OpenUniStream()
	if err != nil {
		return err
	}
	_, _ = control.Write([]byte{0, 4, 0}) // a control stream with empty settings
	var block bytes.Buffer
	e := qpack.NewEncoder(&block)
	for _, h := range headers {
		_ = e.WriteField(qpack.HeaderField{Name: h[0], Value: h[1]})
	}
	s, err := c.OpenStreamSync(ctx)
	if err != nil {
		return err
	}
	frame := func(kind uint64, body []byte) []byte {
		return append(quicvarint.Append(quicvarint.Append(nil, kind), uint64(len(body))), body...)
	}
	_, _ = s.Write(append(frame(1, block.Bytes()), frame(0, []byte(second))...))
	_ = s.Close()
	_ = s.SetReadDeadline(time.Now().Add(time.Second))
	_, _ = io.ReadAll(s)
	return nil
}

func TestNewerRequestsWithTwoMeanings(t *testing.T) {
	r := start(t)
	var mu sync.Mutex
	seen := []string{}
	r.put("pools", "p", pool("p", member(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		body, err := io.ReadAll(q.Body)
		if err != nil {
			return // the proxy cut it off when it saw that the length was wrong
		}
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, q.Method+" "+q.URL.Path+" "+string(body))
	})))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(r.https))
	take := func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := seen
		seen = nil
		return out
	}
	for version, send := range map[string]func(context.Context, string, [][2]string) error{"HTTP/2": overHTTP2, "HTTP/3": overHTTP3} {
		// The same by hand without a second meaning arrives, so the others fail for the right reason.
		if err := send(t.Context(), address, twofoldRequest(nil)); err != nil {
			t.Fatalf("%s: %v", version, err)
		}
		if got := take(); len(got) != 1 || got[0] != "POST /first "+second {
			t.Fatalf("%s: an ordinary request arrives as %q", version, got)
		}
		for name, headers := range twofold {
			if err := send(t.Context(), address, twofoldRequest(headers)); err != nil {
				t.Errorf("%s, %s: %v", version, name, err)
			}
			for _, got := range take() {
				if got != "POST /first "+second { // whole, or not at all
					t.Errorf("%s, %s: the server saw %q", version, name, got)
				}
			}
		}
		if res, _ := r.get(r.url("x.test", "/")); res.StatusCode != 200 {
			t.Errorf("%s: the site answers %d afterwards", version, res.StatusCode)
		}
		time.Sleep(300 * time.Millisecond) // a hidden request could still be on its way
		for _, got := range take() {
			if got != "GET / " {
				t.Errorf("%s: the server saw %q later", version, got)
			}
		}
	}
}
