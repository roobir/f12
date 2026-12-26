package waf

// Which requests F12 hears about, from the engine to the socket.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf/attack"
)

// reports returns the socket for a filter, and a function that waits for its next report.
func reports(t *testing.T) (socket string, next func() attack.Event) {
	dir, err := os.MkdirTemp("", "f12") // shorter than t.TempDir, as macOS limits the path of a socket
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket = filepath.Join(dir, attack.Socket)
	events := make(chan attack.Event, 10)
	go func() {
		if err := attack.Listen(t.Context(), socket, func(e attack.Event) { events <- e }); err != nil {
			t.Errorf("listen: %v", err)
		}
	}()
	return socket, func() attack.Event {
		t.Helper()
		select {
		case e := <-events:
			return e
		case <-time.After(10 * time.Second):
			t.Fatal("no report arrived")
			return attack.Event{}
		}
	}
}

// send passes requests through a filter; at least one rule must match each of them.
func send(t *testing.T, s model.Site, f Filter, uris ...string) {
	t.Helper()
	w, err := Load(s, model.DefaultWAFProfile, f)
	if err != nil {
		t.Fatal(err)
	}
	for _, uri := range uris {
		tx := w.NewTransaction()
		tx.ProcessURI(uri, "POST", "HTTP/1.1") // without a length, rule 920180 matches, but adds only 3 points
		for k, v := range map[string]string{"Host": "x.test", "User-Agent": "test", "Accept": "*/*"} {
			tx.AddRequestHeader(k, v)
		}
		tx.ProcessRequestHeaders()
		if _, err := tx.ProcessRequestBody(); err != nil {
			t.Fatal(err)
		}
		if len(tx.MatchedRules()) == 0 {
			t.Errorf("%s: no rule matched, so this shows nothing", uri)
		}
		tx.ProcessLogging()
		_ = tx.Close()
	}
}

// Only requests that are blocked, or would be, are reported. A rule that matches below the threshold is
// not. Reports arrive in order, so one about the harmless request would come first.
func TestOnlyDecisionsAreReported(t *testing.T) {
	f := rules(t)
	socket, next := reports(t)
	f.Socket = socket
	for _, mode := range []string{model.WAFLearn, model.WAFBlock} {
		send(t, site(mode), f, "/harmless", "/attack?q="+xss)
		if e := next(); e.Path != "/attack" || e.Blocked != (mode == model.WAFBlock) || e.Score < 5 || len(e.Rules) == 0 {
			t.Errorf("%s: the first report is %+v", mode, e)
		}
	}
}

// A rule pack can have rules that refuse a request without a score. On trial, they must be reported too.
func TestRulesWithoutScoreAreReported(t *testing.T) {
	const always = "/always" // more parameters than F12 allows
	for rule, want := range map[string]string{
		`id:942999,phase:2,deny,status:403,t:none,msg:'A zebra'`:        "/",
		"id:942999,phase:2,t:none,\\\n  deny,\\\n  msg:'A zebra'":       "/",
		`id:942999,phase:2,t:none,msg:'A zebra',DENY`:                   "/",
		`id:942999,phase:2,block,t:none,msg:'A zebra'`:                  always,
		`id:942999,phase:2,pass,t:none,msg:'Rules would deny this one'`: always,
	} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "rules"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "rules", "ZEBRA.conf"), []byte(`SecRule ARGS "@contains zebra" "`+rule+`"`), 0o600); err != nil {
			t.Fatal(err)
		}
		pack, err := rulepack.Open(rulepack.Ref{Version: "4.99.0"}, dir)
		if err != nil {
			t.Fatal(err)
		}
		socket, next := reports(t)
		send(t, site(model.WAFBlock), Filter{Rules: pack, Socket: socket, Trial: true}, "/?a=zebra", always+"?"+strings.Repeat("a=1&", 1001))
		if e := next(); e.Path != want || e.Blocked || e.Trial != "4.99.0" {
			t.Errorf("%s: the first report is %+v, not one about %s", rule, e, want)
		}
	}
}
