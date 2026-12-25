package e2e

// New firewall rules in a real Envoy: their trial, their use, and packs that do not work.

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

// zebra is a rule that no older pack has.
const zebra = `SecRule ARGS "@contains zebra" "id:942999,phase:2,block,t:none,msg:'A zebra',severity:'CRITICAL',setvar:'tx.inbound_anomaly_score_pl1=+%{tx.critical_anomaly_score}'"`

func echo(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/slow" {
		io.Copy(w, r.Body)
		return
	}
	fmt.Fprintln(w, "begin")
	w.(http.Flusher).Flush()
	<-r.Context().Done()
}

func TestNewRulesReportFirst(t *testing.T) {
	r, events := protected(t, echo, model.SiteWAF{Mode: model.WAFBlock})
	page := func(q string) int {
		t.Helper()
		res, _ := r.get(r.url("x.test", "/?q="+url.QueryEscape(q)))
		return res.StatusCode
	}
	res, err := r.client().Get(r.url("x.test", "/slow"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	open := bufio.NewReader(res.Body)
	if line, err := open.ReadString('\n'); err != nil || line != "begin\n" {
		t.Fatalf("a long answer: %q %v", line, err)
	}
	ended := make(chan error, 1)
	go func() { _, err := open.ReadByte(); ended <- err }()

	if _, err := r.rules.Add(t.Context(), r.newer("4.99.0", zebra)); err != nil {
		t.Fatal(err)
	}
	if a, z := page(script), page("zebra"); a != 403 || z != 200 {
		t.Errorf("during the trial an attack gave %d and a zebra %d", a, z)
	}
	r.eventually("reports of both packs", func() bool {
		return found(events(), "4.99.0", 942999) == 1 && found(events(), "4.99.0", 941100) == 1 && found(events(), "", 941100) == 1 && found(events(), "", 942999) == 0
	})
	big := `{"text":"` + strings.Repeat("all fine ", 60_000) + `"}`
	for body, want := range map[string]int{`{"animal":"zebra"}`: 200, `{"a":"` + script + `"}`: 403, big: 200} {
		res, err := r.client().Post(r.url("x.test", "/"), "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != want || want == 200 && string(got) != body {
			t.Errorf("a body of %d bytes through both filters: %d, and %d bytes came back", len(body), res.StatusCode, len(got))
		}
	}
	if err := r.rules.Enforce(t.Context(), "4.99.0", nil); err != nil {
		t.Fatal(err)
	}
	if a, z := page(script), page("zebra"); a != 403 || z != 403 {
		t.Errorf("after the trial an attack gave %d and a zebra %d", a, z)
	}
	if err := r.rules.Enforce(t.Context(), "4.25.3", nil); err != nil {
		t.Fatal(err)
	}
	if a, z := page(script), page("zebra"); a != 403 || z != 200 {
		t.Errorf("after going back an attack gave %d and a zebra %d", a, z)
	}
	select {
	case err := <-ended:
		t.Errorf("changing rules ended an open connection: %v", err)
	default:
	}
}

func found(events []attack.Event, trial string, rule int) (n int) {
	for _, e := range events {
		for _, m := range e.Rules {
			if e.Trial == trial && m.ID == rule {
				n++
			}
		}
	}
	return n
}

func TestBrokenRulesChangeNothing(t *testing.T) {
	r, _ := protected(t, hello, model.SiteWAF{Mode: model.WAFBlock})
	if _, err := r.rules.Add(t.Context(), r.newer("4.99.0", `SecRule NONSENSE "x" "id:942999"`)); err == nil {
		t.Error("rules that do not load were accepted")
	}
	if res, _ := r.get(r.url("x.test", "/?q="+url.QueryEscape(script))); res.StatusCode != 403 {
		t.Errorf("an attack afterwards: %d", res.StatusCode)
	}
	if st, err := r.rules.Status(t.Context()); err != nil || st.Active.Version != "4.25.3" || st.Staged != nil {
		t.Errorf("status %+v %v", st, err)
	}
}

func TestOtherHostsTryNewRules(t *testing.T) {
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
	if _, err := r.rules.Add(t.Context(), r.newer("4.99.0", zebra)); err != nil {
		t.Fatal(err)
	}
	r.hostIs(hosts.Current)
	for q, want := range map[string]int{"zebra": 200, script: 403} {
		if res, _ := r.get(r.url("x.test", "/?q="+url.QueryEscape(q))); res.StatusCode != want {
			t.Errorf("%s: %d", q, res.StatusCode)
		}
	}
	r.eventually("the finding on the control host", func() bool {
		st, err := r.rules.Status(t.Context())
		usual, err2 := r.store.Attacks(t.Context(), store.AttackFilter{Limit: 10})
		return err == nil && err2 == nil && st.Staged.Findings == 1 && len(usual) == 1
	})
}
