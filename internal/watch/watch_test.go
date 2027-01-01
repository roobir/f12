package watch

// When a problem is reported, and when it is over.

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

type memory struct {
	started, ended int
	fail           error
	open           []store.Incident
}

func (m *memory) StartIncident(context.Context, store.Incident) (int64, error) {
	m.started++
	return int64(m.started), m.fail
}
func (m *memory) EndIncident(context.Context, int64, int64) error         { m.ended++; return m.fail }
func (m *memory) OpenIncidents(context.Context) ([]store.Incident, error) { return m.open, nil }

func TestStartsAndEndsOnce(t *testing.T) {
	log := &memory{}
	tr, err := newTracker(t.Context(), log)
	if err != nil {
		t.Fatal(err)
	}
	down := Condition{Code: SiteDown, Object: "s", Severity: Critical}
	busy := Condition{Code: CPUHigh, Severity: Warning, Rounds: 3}
	round := func(found ...Condition) { tr.update(t.Context(), found, nil) }
	round(down, busy)
	round(down, busy)
	round() // a moment without
	round(down, busy)
	if log.started != 1 || log.ended != 0 || len(tr.current()) != 1 {
		t.Fatalf("a problem that comes and goes is one, and a short peak is none: %+v, %+v", log, tr.current())
	}
	round(down, busy)
	round(down, busy)
	if now := tr.current(); len(now) != 2 || now[0].Code != SiteDown {
		t.Errorf("the critical one comes first: %+v", now)
	}
	tr.update(t.Context(), nil, []string{SiteDown})
	tr.update(t.Context(), nil, []string{SiteDown})
	if now := tr.current(); len(now) != 1 || log.ended != 1 {
		t.Errorf("no news about a site is not good news: %+v", now)
	}
	round()
	if now := tr.current(); len(now) != 1 || !now[0].Fading {
		t.Errorf("gone for one look: %+v", now)
	}
	round()
	if len(tr.current()) != 0 || log.ended != 2 {
		t.Errorf("%+v", log)
	}
}

func TestGoesOnAfterARestart(t *testing.T) {
	log := &memory{open: []store.Incident{{ID: 7, Code: SiteDown, Object: "s"}}}
	tr, err := newTracker(t.Context(), log)
	if err != nil {
		t.Fatal(err)
	}
	tr.update(t.Context(), []Condition{{Code: SiteDown, Object: "s"}}, nil)
	if log.started != 0 || tr.current()[0].ID != 7 {
		t.Errorf("%+v", tr.current())
	}
}

func TestDatabaseFailureIsStillShown(t *testing.T) {
	tr, _ := newTracker(t.Context(), &memory{fail: errors.New("full")})
	tr.update(t.Context(), []Condition{{Code: DatabaseFailed}}, nil)
	if len(tr.current()) != 1 {
		t.Error("a problem that cannot be stored is not shown")
	}
}

func codes(v view) (out []string) {
	if v.config == nil {
		v.config = &model.Config{}
	}
	found, _ := v.conditions()
	for _, c := range found {
		out = append(out, c.Code+"/"+c.Severity)
	}
	return out
}

func TestConditions(t *testing.T) {
	now := time.Now()
	up := live.Sample{Engine: true}
	config := &model.Config{Pools: []model.Pool{{ID: "p", Name: "app"}}, Sites: []model.Site{{ID: "s", Name: "shop", Enabled: true, PoolID: "p"}, {ID: "off", PoolID: "p"}}}
	members := func(states ...string) live.Sample {
		s := live.Sample{Engine: true, Pools: map[string][]live.Member{}, Sites: map[string]live.Site{"s": {PerSecond: 10, Errors: 1}}}
		for _, state := range states {
			s.Pools["p"] = append(s.Pools["p"], live.Member{State: state})
		}
		return s
	}
	for name, c := range map[string]struct {
		view view
		want []string
	}{
		"all is well":        {view{sample: up}, nil},
		"no engine":          {view{local: true}, []string{"ENGINE_DOWN/critical"}},
		"no engine expected": {view{}, nil},
		"one server":         {view{config: config, sample: members(live.Healthy, live.Failed)}, []string{"SERVER_DOWN/warning", "ERROR_RATE_HIGH/warning"}},
		"no server":          {view{config: config, sample: members(live.Failed)}, []string{"SERVER_DOWN/warning", "SITE_DOWN/critical", "ERROR_RATE_HIGH/warning"}},
		"not checked":        {view{config: config, sample: members(live.Failed, live.Unchecked)}, []string{"SERVER_DOWN/warning", "ERROR_RATE_HIGH/warning"}},
		"only errors":        {view{config: config, sample: live.Sample{Engine: true, Sites: map[string]live.Site{"s": {Failing: true}}}}, []string{"SITE_DOWN/critical"}},
		"attacks": {view{config: config, sample: up, attacks: []store.AttackCount{{Site: "s", Blocked: 150, Learned: 50}, {Site: "gone", Blocked: 900}}},
			[]string{"ATTACK_WAVE/warning"}},
		"hosts": {view{sample: up, hosts: []hosts.View{{}, {Online: true}, {Online: true, EngineUp: true, State: hosts.Rejected}, {Online: true, EngineUp: true}}},
			[]string{"HOST_LOST/critical", "HOST_FAILED/critical", "HOST_FAILED/warning"}},
		"certificates": {view{sample: up, now: now, certs: []store.Certificate{{NotAfter: now.Add(-time.Hour).Unix()},
			{NotAfter: now.Add(20 * 24 * time.Hour).Unix(), Source: store.SourceImport}, {NotAfter: now.Add(20 * 24 * time.Hour).Unix(), Source: store.SourceACME}, {LastError: "x", Source: store.SourceACME}}},
			[]string{"CERT_EXPIRING/critical", "CERT_EXPIRING/warning", "CERT_FAILED/warning"}},
		"the machine": {view{sample: up, saving: errors.New("read-only"), health: machine.Health{Disk: &machine.Space{Used: 98, Total: 100}, Memory: &machine.Space{Used: 91, Total: 100}, CPU: &machine.CPU{Percent: 99}}},
			[]string{"DATABASE_FAILED/critical", "DISK_LOW/critical", "MEMORY_HIGH/warning", "CPU_HIGH/warning"}},
		"the DNS option": {view{sample: up, noAAAA: true}, []string{"DNS_OPTION/warning"}},
		"systems": {view{sample: up, base: &base.Status{Packages: []base.Package{{Security: true}, {}}}, hosts: []hosts.View{{Online: true, EngineUp: true, Base: &base.Status{Packages: []base.Package{{}}}}}},
			[]string{"SYSTEM_UPDATES/warning"}},
		"other news": {view{sample: up, problem: "x", crowdsec: "y"}, []string{"CONFIG_PROBLEM/warning", "CROWDSEC_LOST/warning"}},
	} {
		if got := codes(c.view); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
