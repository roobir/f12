package e2e

// The attack filter must not change, lose or delay what it lets through.

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
)

// Large and slow bodies must arrive complete although only their beginning is inspected.
func TestFilterPassesBodiesUnchanged(t *testing.T) {
	r, _ := protected(t, func(w http.ResponseWriter, q *http.Request) {
		h := sha256.New()
		n, err := io.Copy(h, q.Body)
		fmt.Fprintf(w, "%d %x %v", n, h.Sum(nil), err)
	}, model.SiteWAF{Mode: model.WAFBlock})
	for _, size := range []int{1, 100, 128 << 10, 128<<10 + 1, 900 << 10, 20 << 20} {
		for _, kind := range []string{"application/json", "application/octet-stream", "text/plain"} {
			body := []byte(`"` + strings.Repeat("a", size) + `"`)
			res, err := r.client().Post(r.url("x.test", "/up"), kind, bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			got, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if want := fmt.Sprintf("%d %x <nil>", len(body), sha256.Sum256(body)); string(got) != want {
				t.Errorf("%d bytes of %s: %d %.200q", size, kind, res.StatusCode, got)
			}
		}
	}
}

// Server-sent events have to arrive one by one, not when the answer ends.
func TestFilterDoesNotHoldBackAnswers(t *testing.T) {
	next := make(chan struct{})
	r, _ := protected(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: 1\n\n")
		w.(http.Flusher).Flush()
		<-next
	}, model.SiteWAF{Mode: model.WAFBlock})
	defer close(next)
	c := r.client()
	c.Timeout = 5 * time.Second
	res, err := c.Get(r.url("x.test", "/events"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if n, err := res.Body.Read(make([]byte, 100)); n == 0 {
		t.Errorf("the first event was held back: %v", err)
	}
}

// An app may take a body for JSON, whether it calls itself text or nothing at all. A stream has no length either.
func TestFilterReadsText(t *testing.T) {
	r, _ := protected(t, hello, model.SiteWAF{Mode: model.WAFBlock})
	for _, c := range []struct {
		body, kind string
		want       int
	}{
		{`{"user":"admin' OR 1=1--"}`, "", 403},
		{`{"q":"1 UNION SELECT password FROM users--"}`, "", 403},
		{`{"q":"1 UNION SELECT password FROM users--"}`, "text/plain", 403},
		{`{"html":"<img/src/onerror=import('//evil.example')>"}`, "text/plain", 403},
		{"{\"level\":\"info\"}\n{\"text\":\"Tom \\u0026 Jerry\"}\n", "application/x-ndjson", 200},
		{"What's new?\nNothing, see you at 5.", "text/plain", 200},
	} {
		req, err := http.NewRequestWithContext(t.Context(), "POST", r.url("x.test", "/"), io.NopCloser(strings.NewReader(c.body)))
		if err != nil {
			t.Fatal(err)
		}
		if c.kind != "" {
			req.Header.Set("Content-Type", c.kind)
		}
		res, err := r.client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%q as %q: %d", c.body, c.kind, res.StatusCode)
		}
	}
}
