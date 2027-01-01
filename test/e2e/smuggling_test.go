package e2e

// Requests that say two things about their own length. If F12 and a server believed different ones, a visitor could hide a
// second request in the first, past sign-in and the filter.

import (
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRequestsWithTwoLengths(t *testing.T) {
	r := start(t)
	var mu sync.Mutex
	seen := []string{}
	r.put("pools", "p", pool("p", member(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		body, _ := io.ReadAll(q.Body)
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, q.Method+" "+q.URL.Path+" "+string(body))
	})))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	const hidden = "GET /hidden HTTP/1.1\r\nHost: x.test\r\n\r\n"
	size := "Content-Length: " + strconv.Itoa(len("0\r\n\r\n"+hidden)) + "\r\n"
	for name, headers := range map[string]string{
		"both ways":             size + "Transfer-Encoding: chunked\r\n",
		"both, the other order": "Transfer-Encoding: chunked\r\n" + size,
		"two lengths":           "Content-Length: 5\r\n" + size,
		"a list of lengths":     "Content-Length: 5, 45\r\n",
		"a signed length":       "Content-Length: +5\r\n",
		"a length in hex":       "Content-Length: 0x5\r\n",
		"an unknown coding":     size + "Transfer-Encoding: xchunked\r\n",
		"two codings":           "Transfer-Encoding: chunked\r\nTransfer-Encoding: identity\r\n",
		"a space before colon":  size + "Transfer-Encoding : chunked\r\n",
		"a folded header":       size + "X: a\r\n Transfer-Encoding: chunked\r\n",
		"a tab in the coding":   size + "Transfer-Encoding:\tchunked\r\n",
	} {
		c, err := tls.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(r.https)), &tls.Config{InsecureSkipVerify: true, ServerName: "x.test", NextProtos: []string{"http/1.1"}})
		if err != nil {
			t.Fatal(err)
		}
		_ = c.SetDeadline(time.Now().Add(time.Second))
		_, _ = io.WriteString(c, "POST /first HTTP/1.1\r\nHost: x.test\r\n"+headers+"\r\n0\r\n\r\n"+hidden)
		answer, _ := io.ReadAll(c)
		c.Close()
		text := string(answer)
		refused := strings.HasPrefix(text, "HTTP/1.1 400") || strings.HasPrefix(text, "HTTP/1.1 501")
		// A folded line is one header to Envoy, so that request is fine and its body holds the rest.
		if strings.Count(text, "HTTP/1.1 ") != 1 || refused == (name == "a folded header") {
			t.Errorf("%s: the answer is %.60q", name, text)
		}
		mu.Lock()
		if slices.ContainsFunc(seen, func(s string) bool { return strings.Contains(s, "/hidden") && !strings.HasPrefix(s, "POST /first") }) {
			t.Errorf("%s: the server saw a hidden request: %q", name, seen)
		}
		seen = nil
		mu.Unlock()
	}
}
