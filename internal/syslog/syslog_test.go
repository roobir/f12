package syslog

// What arrives at a server: the format, each transport, and nothing lost or doubled by a restart or an outage.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
	"github.com/roobir/f12/internal/waf/attack"
)

func TestFormat(t *testing.T) {
	m := attackFound(store.Attack{Event: attack.Event{At: 1_700_000_000_123, Client: "192.0.2.1", Host: "x.test", Method: "GET", Path: "/a\"]\n<14>1 forged", Blocked: true,
		Rules: []attack.Rule{{ID: 942100, Message: "SQL", Target: "ARGS:q", Value: "1 or 1"}}}}, "Shop", false)
	got := string(m.format(RFC5424, "f12-1"))
	want := `<132>1 2023-11-14T22:13:20.123Z f12-1 f12 - ATTACK_BLOCKED [f12@32473 kind="attack" result="blocked" ip="192.0.2.1" site="Shop" hostname="x.test" method="GET" path="/a\"\] <14>1 forged" score="0" rules="942100"] 192.0.2.1 blocked on Shop: SQL`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if strings.Contains(got, "1 or 1") {
		t.Error("the matched text is there without being asked for")
	}
	m = attackFound(store.Attack{Event: attack.Event{Rules: []attack.Rule{{ID: 1, Target: "ARGS:q", Value: "1 or 1"}}}}, "Shop", true)
	var out map[string]any
	if err := json.Unmarshal(m.format(JSON, "f12-1"), &out); err != nil || out["matches"] != "1 ARGS:q: 1 or 1" || out["host"] != "f12-1" || out["severity"] != 5.0 {
		t.Errorf("%v %v", out, err)
	}
}

func open(t *testing.T) *store.Store {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	return storetest.Open(t, t.TempDir(), box)
}

func begin(t *testing.T, st *store.Store) (s *Service, stop func()) {
	t.Helper()
	s, err := New(t.Context(), st)
	if err != nil {
		t.Fatal(err)
	}
	s.Config = func() *model.Config {
		return &model.Config{Sites: []model.Site{{ID: "s1", Name: "Shop", Hostnames: []string{"x.test"}}}}
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	return s, func() { cancel(); <-done }
}

func keep(ctx context.Context, _ bool, save func(context.Context) error) error { return save(ctx) }

func (s *Service) use(t *testing.T, change func(*Settings)) {
	t.Helper()
	next := defaults()
	next.Enabled, next.Host, next.Protocol = true, "127.0.0.1", TCP
	change(&next)
	if err := s.Save(t.Context(), next, keep); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if _, err := s.store.Secret(t.Context(), positionKey); err == nil {
			return // it has noticed where it starts
		}
	}
	t.Fatal("the export did not start")
}
