package upgrade

// New settings reach one proxy first. A bad change must never reach the second one.

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func TestABadChangeStopsAtTheFirstHost(t *testing.T) {
	control, data := os.Getenv("F12_CONTROL_IMAGE"), os.Getenv("F12_DATA_IMAGE")
	if control == "" || data == "" {
		t.Skip("F12_CONTROL_IMAGE and F12_DATA_IMAGE are not set")
	}
	r := start(t) // its own proxy is the third host, in the same group
	r.setUp()
	edges := [2]string{r.name + "-a", r.name + "-b"}
	all := "=current " + edges[0] + "=current " + edges[1] + "=current"
	for _, name := range edges {
		var code struct{ Code string }
		if err := r.call("POST", "hosts", map[string]string{"name": name, "group": "edge", "address": r.name}, &code); err != nil {
			t.Fatal(err)
		}
		r.place(name, data, "-e", "F12_JOIN_CODE="+code.Code)
	}
	r.addSite("app.test")
	edit(r, "sites", func(s *model.Site) { s.Groups = []string{"edge"} })
	r.must("POST", "publish", map[string]string{"comment": "to the edge"})
	r.hostsAre(all)
	first, second := r.visits(edges[0]), r.visits(edges[1])
	r.eventually("visitors on both", func() bool { return first.good.Load() > 100 && second.good.Load() > 100 })
	second.bad.Store(0)

	port := r.host.Listener.Addr().(*net.TCPAddr).Port
	refused := func(what, want string) {
		t.Helper()
		began := time.Now()
		err := r.call("POST", "publish", map[string]string{"comment": what}, nil)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", what, err)
		}
		t.Logf("%s, after %s: %v", what, time.Since(began).Round(100*time.Millisecond), err)
		r.hostsAre(all)
		if n := second.bad.Load(); n > 0 {
			t.Errorf("%s: %d errors on the second host", what, n)
		}
	}
	edit(r, "pools", func(p *model.Pool) { p.Members[0].Port = 1 }) // nobody listens there
	refused("a pool that does not work", "server errors, compared with 0%")
	t.Logf("%d errors on the first host", first.bad.Load())

	edit(r, "pools", func(p *model.Pool) { p.Members[0].Port, p.Members[0].Weight = port, 2 })
	go func() { time.Sleep(3 * time.Second); r.docker("kill", edges[0]) }()
	refusedBy := time.Now()
	if err := r.call("POST", "publish", map[string]string{"comment": "the first host dies"}, nil); err == nil || !strings.Contains(err.Error(), "taken back") {
		t.Errorf("the first host died: %v", err)
	} else {
		t.Logf("the first host died, after %s: %v", time.Since(refusedBy).Round(100*time.Millisecond), err)
	}
	r.must("POST", "publish", map[string]string{"comment": "again, without it"})
	r.docker("start", edges[0])
	r.hostsAre(all)

	edit(r, "pools", func(p *model.Pool) { p.Members[0].Weight = 3 })
	began := time.Now()
	r.must("POST", "publish", map[string]string{"comment": "a good change"})
	t.Logf("a good change took %s", time.Since(began).Round(100*time.Millisecond))
	if n := second.bad.Load(); n > 0 {
		t.Errorf("%d of %d requests failed on the second host", n, n+second.good.Load())
	}
	t.Logf("second host: %d requests, %d failed", second.good.Load()+second.bad.Load(), second.bad.Load())
}

// edit changes the only object of a kind in the draft.
func edit[T any](r *rig, kind string, change func(*T)) {
	r.t.Helper()
	var draft []store.Object
	if err := r.call("GET", "draft", nil, &draft); err != nil {
		r.t.Fatal(err)
	}
	for _, o := range draft {
		if o.Kind != kind {
			continue
		}
		var body T
		if err := json.Unmarshal(o.Body, &body); err != nil {
			r.t.Fatal(err)
		}
		change(&body)
		r.must("PUT", "draft", []any{map[string]any{"kind": kind, "id": o.ID, "version": o.Version, "body": body}})
	}
}

type visits struct{ good, bad atomic.Int64 }

// visits sends about a hundred requests per second to one host until the test ends.
func (r *rig) visits(host string) *visits {
	v, ctx := &visits{}, r.t.Context()
	c := (&rig{public: host + ":8443"}).visitor()
	c.Timeout = 2 * time.Second
	go func() {
		for ; ctx.Err() == nil; sleep(ctx, 10*time.Millisecond) {
			if err := fetch(c, "app.test"); err == nil {
				v.good.Add(1)
			} else if ctx.Err() == nil {
				v.bad.Add(1)
			}
		}
	}()
	return v
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
