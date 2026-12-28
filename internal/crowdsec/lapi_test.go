package crowdsec

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/blocklist"
)

// lapi is CrowdSec's local API, as far as F12 uses it.
type lapi struct {
	*httptest.Server
	full, delta string
	down        bool
	asked       []string
}

func newLAPI(t *testing.T) *lapi {
	l := &lapi{full: `{"new":null,"deleted":null}`, delta: `{"new":[],"deleted":[]}`}
	l.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path != "/v1/decisions/stream":
			http.NotFound(w, r)
		case r.Header.Get("X-Api-Key") != "key":
			w.WriteHeader(http.StatusForbidden)
		case l.down:
			w.WriteHeader(http.StatusInternalServerError)
		case r.Method == http.MethodHead:
		case r.URL.Query().Get("startup") == "true":
			l.asked = append(l.asked, "all")
			w.Write([]byte(l.full))
		default:
			l.asked = append(l.asked, "news")
			w.Write([]byte(l.delta))
		}
	}))
	t.Cleanup(l.Close)
	return l
}

func ban(id, value, scope, duration string) string {
	return `{"id":` + id + `,"origin":"CAPI","scenario":"x","type":"ban","scope":"` + scope + `","value":"` + value + `","duration":"` + duration + `"}`
}

type follower struct {
	*Service
	server *Server
	got    []string // what is blocked after each publication
}

func follow(l *lapi) *follower {
	f := &follower{server: &Server{URL: l.URL + "/", Key: "key"}}
	f.Service = New(func(context.Context) (*Server, error) { return f.server, nil }, func(b blocklist.List) {
		text := []string{}
		for _, p := range b.Sorted().Ranges(time.Now()) {
			text = append(text, p.String())
		}
		f.got = append(f.got, strings.Join(text, " "))
	})
	return f
}

func (f *follower) want(t *testing.T, what string, published int, last string) {
	t.Helper()
	if len(f.got) != published || published > 0 && f.got[published-1] != last {
		t.Fatalf("%s: published %q, want %d with %q at the end", what, f.got, published, last)
	}
}
