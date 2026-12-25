package e2e

// Envoy on another host: an agent connects it to a control plane that carries no traffic.

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/xds"
)

func TestRemoteHostSurvivesOutages(t *testing.T) {
	r := startRig(t, true)
	stop := r.startAgent()
	defer func() { stop() }()
	r.hostIs(hosts.Current)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()
	if got := r.who("x.test"); got != "a" { // publishing waits for the host, so there is no delay
		t.Fatalf("reached %q", got)
	}

	finish := r.load(r.url("x.test", "/"))
	r.controlDown()
	time.Sleep(2 * time.Second)
	r.noFailures(finish)
	stop() // the whole host restarts, so only the copy on its disk is left
	stop = r.runAgent("")
	if err := r.engine.Restart(); err != nil {
		t.Fatal(err)
	}
	r.eventually("Envoy to recover without a control plane", func() bool {
		res, err := r.client().Get(r.url("x.test", "/"))
		if err != nil {
			return false
		}
		res.Body.Close()
		return res.StatusCode == http.StatusOK
	})

	finish = r.load(r.url("x.test", "/"))
	r.controlUp()
	r.hostIs(hosts.Current)
	r.put("sites", "n", site("n", "new.test", "p"))
	r.commit()
	if got := r.who("new.test"); got != "a" {
		t.Errorf("a site added after the outage reached %q", got)
	}
	r.noFailures(finish)
}

func TestRemoteRefusalAndRemoval(t *testing.T) {
	r := startRig(t, true)
	defer r.startAgent()()
	r.hostIs(hosts.Current)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "x.test", "p"))
	r.commit()

	r.put("tls", "t", model.TLSProfile{ID: "t", Name: "t", MinVersion: "1.2", Ciphers: []string{"NO-SUCH-CIPHER"}})
	bad := site("s", "x.test", "p")
	bad.TLSID = "t"
	r.put("sites", "s", bad)
	_, err := r.ctl.Commit(t.Context(), "test", "")
	if !errors.Is(err, xds.ErrRejected) || !strings.Contains(err.Error(), "edge: ") || !strings.Contains(err.Error(), "NO-SUCH-CIPHER") {
		t.Errorf("commit error: %v", err)
	}
	r.hostIs(hosts.Current) // back on the settings before
	if got := r.who("x.test"); got != "a" {
		t.Errorf("site broken after a refused change: %q", got)
	}

	if _, err := r.fleet.Remove(t.Context(), r.host().ID); err != nil {
		t.Fatal(err)
	}
	r.put("sites", "s", site("s", "other.test", "p"))
	r.commit()
	time.Sleep(time.Second)
	if got := r.who("x.test"); got != "a" {
		t.Errorf("a removed host must keep its last settings, reached %q", got)
	}
}
