package e2e

// The attack filter inside a real Envoy.

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

const script = "<script>alert(1)</script>"

// protected starts a rig with one site behind the filter and collects what it reports.
func protected(t *testing.T, handler http.HandlerFunc, w model.SiteWAF) (*rig, func() []attack.Event) {
	r := start(t)
	if !r.filters() {
		t.Skip("F12_MODULES and F12_RULES are not set")
	}
	var mu sync.Mutex
	events := []attack.Event{}
	go attack.Listen(t.Context(), filepath.Join(r.dir, attack.Socket), func(e attack.Event) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, e)
	})
	backend := httptest.NewServer(handler)
	t.Cleanup(backend.Close)
	r.put("pools", "p", pool("p", member(t, backend)))
	s := site("s", "x.test", "p")
	s.WAF = w
	r.put("sites", "s", s)
	open := site("open", "open.test", "p")
	r.put("sites", "open", open)
	r.commit()
	return r, func() []attack.Event {
		mu.Lock()
		defer mu.Unlock()
		return append([]attack.Event{}, events...)
	}
}

func hello(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "hello") }

func TestFilterBlocksAndReports(t *testing.T) {
	r, events := protected(t, hello, model.SiteWAF{Mode: model.WAFBlock})
	var page []string // what the visitor sees
	attackURL := "/find?token=abc&q=" + url.QueryEscape(script)
	if res, body := r.get(r.url("x.test", "/find?q=shoes")); res.StatusCode != 200 {
		t.Errorf("an ordinary request: %d %q", res.StatusCode, body)
	}
	if res, body := r.get(r.url("x.test", attackURL), "X-Request-Id", "mine", "Accept", "text/html"); res.StatusCode != 403 || body == "hello" {
		t.Errorf("an attack: %d %q", res.StatusCode, body)
	} else {
		page = supportID.FindStringSubmatch(body)
	}
	if res, _ := r.get(r.url("open.test", attackURL)); res.StatusCode != 200 {
		t.Errorf("a site without the filter: %d", res.StatusCode)
	}
	if status, _, err := r.getH3("x.test", &tls.Config{}); err != nil || status != 200 {
		t.Errorf("over HTTP/3: %d %v", status, err)
	}
	r.eventually("a report", func() bool { return len(events()) > 0 })
	e := events()[0]
	t.Logf("%+v", e)
	if e.Site != "s" || e.Client != "127.0.0.1" || e.Host != "x.test" || e.Method != "GET" || e.Path != "/find" || !e.Blocked || e.Score < 5 || e.Request == "mine" || e.Request == "" {
		t.Errorf("the report is wrong: %+v", e)
	}
	if len(page) != 3 || page[1] != "" || page[2] != e.Request {
		t.Errorf("the page shows %q for the event %s", page, e.Request)
	}
	if len(e.Rules) == 0 || !strings.HasSuffix(e.Rules[0].Target, ":q") || !strings.Contains(e.Rules[0].Value, "script") {
		t.Errorf("the rules are wrong: %+v", e.Rules)
	}
}

func TestLearningReportsButPasses(t *testing.T) {
	r, events := protected(t, hello, model.SiteWAF{Mode: model.WAFLearn})
	if res, body := r.get(r.url("x.test", "/?q="+url.QueryEscape(script))); res.StatusCode != 200 || body != "hello" {
		t.Errorf("learning blocked: %d %q", res.StatusCode, body)
	}
	r.eventually("a report", func() bool { return len(events()) == 1 && !events()[0].Blocked && events()[0].Score >= 5 })
}

func TestOtherHostsReportAttacks(t *testing.T) {
	r := startRig(t, true)
	if !r.filters() {
		t.Skip("F12_MODULES and F12_RULES are not set")
	}
	stop := r.startAgent()
	defer stop()
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	s := site("s", "x.test", "p")
	s.WAF.Mode = model.WAFBlock
	r.put("sites", "s", s)
	r.eventually("the host", func() bool { return r.host().Online })
	r.commit()
	r.hostIs(hosts.Current)
	if res, _ := r.get(r.url("x.test", "/?q="+url.QueryEscape(script))); res.StatusCode != 403 {
		t.Errorf("an attack on another host: %d", res.StatusCode)
	}
	r.eventually("the event on the control host", func() bool {
		list, err := r.store.Attacks(t.Context(), store.AttackFilter{Site: "s", Limit: 10})
		return err == nil && len(list) == 1 && list[0].Node == "edge" && list[0].Blocked
	})
}
