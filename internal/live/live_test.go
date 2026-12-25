package live

import (
	"context"
	"testing"
	"time"
)

const stats = `{"stats":[
 {"name":"vhost.git.route.site.upstream_rq_completed","value":300},{"name":"vhost.git.route.site.upstream_rq_5xx","value":4},{"name":"vhost.unknown.other","value":9},{"name":"http.f12.rbac.listed.policy.git.denied","value":7},{"name":"http.f12.rbac.listed.policy.git.shadow_denied","value":1},{"name":"http.f12.rbac.listed.denied","value":70},{"name":"site.git.http_local_rate_limit.rate_limited","value":50},
 {"histograms":{"supported_quantiles":[0,25,50,75],"computed_quantiles":[{"name":"vhost.git.route.site.upstream_rq_time","values":[{"interval":1,"cumulative":1},{"interval":2,"cumulative":2},{"interval":18,"cumulative":9},{"interval":30,"cumulative":30}]}]}}]}`

func TestRates(t *testing.T) {
	now := time.Now()
	r := reading{at: now, sites: map[string]counters{}}
	if err := r.addStats([]byte(stats)); err != nil {
		t.Fatal(err)
	}
	before := &reading{at: now.Add(-2 * time.Second), sites: map[string]counters{"git": {total: 100, errors: 0}}}
	if got := r.since(before).Sites["git"]; got != (Site{PerSecond: 100, Errors: 2, Refused: 25, Listed: 4, Millis: 18}) {
		t.Errorf("rates %+v", got)
	}
	before.sites["git"] = counters{total: 1_000_000}
	if got := r.since(before).Sites["git"]; got.PerSecond != 150 {
		t.Errorf("after an Envoy restart: %+v", got)
	}
	if got := r.since(nil).Sites["git"]; got.PerSecond != 0 {
		t.Errorf("the first sample has no rate yet: %+v", got)
	}
}

func TestMemberStates(t *testing.T) {
	host := func(health string) string {
		return `{"hostname":"app","address":{"socket_address":{"address":"192.0.2.1","port_value":80}},"health_status":{` + health + `},"stats":[{"name":"rq_active","value":"7","type":"GAUGE"}]}`
	}
	doc := `{"cluster_statuses":[{"name":"other"},{"name":"pool-p","host_statuses":[` + host(`"eds_health_status":"HEALTHY"`) + `,` + host(`"eds_health_status":"DRAINING"`) + `,` +
		host(`"eds_health_status":"UNHEALTHY"`) + `,` + host(`"eds_health_status":"HEALTHY","failed_active_health_check":true`) + `]}]}`
	pools, err := parsePools([]byte(doc))
	if err != nil || len(pools) != 1 {
		t.Fatalf("%v %v", pools, err)
	}
	for i, want := range []string{Healthy, Draining, Offline, Failed} {
		if m := pools["p"][i]; m.State != want || m.Active != 7 || m.Address != "192.0.2.1:80" {
			t.Errorf("member %d: %+v, want %s", i, m, want)
		}
	}
}

func TestHubReportsAnOutageAndEnds(t *testing.T) {
	h := New(NewSampler("/none").Sample)
	h.every = time.Millisecond
	ctx, cancel := context.WithCancel(t.Context())
	samples, stop := h.Subscribe()
	defer stop()
	go h.Run(ctx)
	if s := <-samples; s.Engine {
		t.Error("an unreachable Envoy is shown as running")
	}
	cancel()
	for range samples { // must be closed, or open pages would keep F12 from stopping
	}
}
