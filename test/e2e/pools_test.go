package e2e

// Pools: member states, standby groups and monitors.

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestMemberStates(t *testing.T) {
	r := start(t)
	a, b := member(t, named(t, "a")), member(t, named(t, "b"))
	p := pool("p", a, b)
	p.Persistence = model.Persistence{Kind: "cookie", CookieName: "f12", TTLSecs: 600}
	r.put("pools", "p", p)
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()

	cookie := ""
	for range 10 { // find a client that is pinned to a
		res, body := r.get(r.url("x.test", "/"))
		if strings.HasPrefix(body, "a ") {
			cookie = res.Header.Get("Set-Cookie")
			break
		}
	}
	for _, want := range []string{"HttpOnly", "Secure", "SameSite=Lax", "Max-Age=600"} {
		if !strings.Contains(cookie, want) {
			t.Errorf("cookie %q lacks %s", cookie, want)
		}
	}
	pin, _, _ := strings.Cut(cookie, ";")
	expect := func(state, sticky, fresh string) {
		t.Helper()
		for range 8 {
			if got := r.who("x.test", "Cookie", pin); got != sticky {
				t.Fatalf("%s: sticky client reached %s, want %s", state, got, sticky)
			}
			if got := r.who("x.test"); !strings.Contains(fresh, got) {
				t.Fatalf("%s: new client reached %s, want %s", state, got, fresh)
			}
		}
	}
	expect("enabled", "a", "a|b")
	p.Members[0].State = model.MemberDrain
	r.put("pools", "p", p)
	r.commit()
	expect("draining", "a", "b")
	p.Members[0].State = model.MemberOffline
	r.put("pools", "p", p)
	r.commit()
	expect("offline", "b", "b")
	p.Members[1].State = model.MemberOffline
	r.put("pools", "p", p)
	r.commit()
	expect("all offline", "503", "503")
}

func TestPriorityGroupsAndMonitor(t *testing.T) {
	r := start(t)
	var sick [3]atomic.Bool
	members := []model.Member{}
	for i := range 3 {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			if q.URL.Path == "/health" && sick[i].Load() {
				io.WriteString(w, "status: broken") // still 200: only the body tells
				return
			}
			fmt.Fprintf(w, "primary status: fine")
		}))
		t.Cleanup(s.Close)
		members = append(members, member(t, s))
	}
	standby := member(t, named(t, "standby"))
	standby.Group = 1
	p := pool("p", append(members, standby)...)
	p.MinActive, p.MonitorID = 2, "m"
	r.put("monitors", "m", model.Monitor{ID: "m", Name: "m", Kind: "http", Path: "/health", Contains: "fine", Interval: 1, Timeout: 1, Rise: 1, Fall: 1})
	// The standby answers its own path in the body, so give it a health path that matches too.
	r.put("pools", "p", p)
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	share := func() int {
		n := 0
		for range 40 {
			if r.who("x.test") == "primary" {
				n++
			}
		}
		return n
	}
	r.eventually("primary group in use", func() bool { return share() == 40 })
	sick[0].Store(true)
	r.eventually("two healthy members still take everything", func() bool { return share() == 40 })
	sick[1].Store(true)
	sick[2].Store(true)
	r.eventually("no healthy primary", func() bool { return share() == 0 })
	sick[1].Store(false)
	sick[2].Store(false)
	r.eventually("primary group back", func() bool { return share() == 40 })
}
