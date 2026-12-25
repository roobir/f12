package e2e

import (
	"context"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// load keeps requesting until stopped and returns the number of successes and the failures.
func (r *rig) load(url string) (stop func() (int64, []string)) {
	ctx, cancel := context.WithCancel(r.t.Context())
	var wg sync.WaitGroup
	var good atomic.Int64
	var mu sync.Mutex
	bad := []string{}
	for range 8 {
		wg.Go(func() {
			c := r.client()
			for ctx.Err() == nil {
				res, err := c.Get(url)
				msg := ""
				if err != nil {
					msg = err.Error()
				} else {
					io.Copy(io.Discard, res.Body)
					res.Body.Close()
					if res.StatusCode != 200 {
						msg = res.Status
					}
				}
				if msg == "" {
					good.Add(1)
				} else {
					mu.Lock()
					bad = append(bad, msg)
					mu.Unlock()
				}
			}
		})
	}
	return func() (int64, []string) { cancel(); wg.Wait(); return good.Load(), bad }
}

func (r *rig) noFailures(stop func() (int64, []string)) {
	r.t.Helper()
	good, bad := stop()
	r.t.Logf("%d requests, %d failed", good, len(bad))
	if len(bad) > 0 || good < 100 {
		r.t.Errorf("%d good, %d failed, first: %v", good, len(bad), bad[:min(3, len(bad))])
	}
}

func TestChangesUnderLoad(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a")), member(t, named(t, "b"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	stop := r.load(r.url("x.test", "/"))
	for i := range 10 {
		id := string(rune('c' + i))
		r.put("sites", id, site(id, id+".test", "p"))
		r.commit()
		time.Sleep(50 * time.Millisecond)
	}
	r.noFailures(stop)
}

// An update replaces the control plane while Envoy keeps running. Traffic must not notice, and the
// new control plane must be able to change the configuration.
func TestControlPlaneRestart(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	stop := r.load(r.url("x.test", "/"))
	time.Sleep(500 * time.Millisecond)
	r.controlDown()
	time.Sleep(2 * time.Second)
	r.controlUp()
	r.put("sites", "n", site("n", "new.test", "p"))
	r.commit()
	r.eventually("a site added after the restart", func() bool { return r.who("new.test") == "a" })
	r.noFailures(stop)
}

func TestCrashRecovery(t *testing.T) {
	r := start(t)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	if err := r.engine.Restart(); err != nil {
		t.Fatal(err)
	}
	r.eventually("traffic after a crash", func() bool {
		res, err := r.client().Get(r.url("x.test", "/"))
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == 200
	})
}
