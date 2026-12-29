package exam

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf"
)

func rules(t *testing.T) waf.Filter { t.Helper(); return rulesFor(t) }

func rulesFor(t testing.TB) waf.Filter {
	t.Helper()
	dir := os.Getenv("F12_RULES")
	if dir == "" {
		t.Skip("F12_RULES is not set; scripts/fetch-rules.sh gets them")
	}
	r, err := rulepack.Open(rulepack.Ref{Version: "4.25.3"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	return waf.Filter{Rules: r}
}

func run(t *testing.T, w model.SiteWAF, o Options) *Result {
	t.Helper()
	if testing.Short() { // with the race detector: it takes 30 times as long, more than an exam may take
		t.Skip("runs without -short")
	}
	s := model.Site{ID: "s", Name: "s", Enabled: true, Kind: model.KindHTTP, Hostnames: []string{"*.x.test"}, WAF: w}
	out, err := Run(t.Context(), s, model.DefaultWAFProfile, rules(t), o)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAWideExceptionShows(t *testing.T) {
	// Without rule 942100 there still are many others for SQL; without all of these there are few.
	wide := model.SiteWAF{Mode: model.WAFLearn}
	for id := 942100; id < 942600; id += 10 {
		wide.Exclusions = append(wide.Exclusions, model.Exclusion{RuleID: id})
	}
	got := run(t, wide, Options{Brief: true})
	let, others := 0, 0
	for _, a := range got.Answers {
		if a.Stopped && !a.Without {
			t.Errorf("%s is only stopped with an exception", a.ID)
		}
		if a.Without && !a.Stopped && a.Kind == "sql" {
			let++
		} else if a.Without && !a.Stopped {
			others++
		}
		if len(a.Levels) > 0 {
			t.Fatal("a brief test compared levels")
		}
	}
	if let < 10 || let < others {
		t.Errorf("the exceptions let %d attacks on the database through, and %d others", let, others)
	}
	if got.Mode != model.WAFLearn {
		t.Errorf("the result says %q", got.Mode)
	}
}

func TestOnlyOneAtATimeAndNotForever(t *testing.T) {
	s := model.Site{ID: "s", Hostnames: []string{"x.test"}}
	running.Lock()
	_, err := Run(t.Context(), s, model.DefaultWAFProfile, rules(t), Options{})
	running.Unlock()
	if !errors.Is(err, ErrBusy) {
		t.Errorf("a second test ran: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Run(ctx, s, model.DefaultWAFProfile, rules(t), Options{}); !errors.Is(err, context.Canceled) {
		t.Errorf("it went on: %v", err)
	}
}

func TestCasesAreWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Cases() {
		if seen[c.ID] || c.Method == "" || c.About == "" || c.Path == "" || c.Path[0] != '/' {
			t.Errorf("%+v", c)
		}
		seen[c.ID] = true
	}
	if len(seen) < 150 {
		t.Errorf("only %d requests", len(seen))
	}
}
