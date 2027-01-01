package hosts

// What a host that was taken over could invent.

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

func TestInventionsOfAHostAreDropped(t *testing.T) {
	r := newRig(t)
	r.service.Sites = func(context.Context) func(string) bool { return func(id string) bool { return id == "shop" } }
	r.service.Watched = func() bool { return false }
	heard := []access.Request{}
	r.service.Requests = func(_ string, in link.Requests) { heard = in.Requests }
	blocked := map[string]int{}
	r.store.Blocked = func(site string, n int) { blocked[site] += n }
	_, p := r.join(r.invite("edge", "dmz", time.Minute))

	events, requests := []attack.Event{{Site: "shop", Blocked: true, At: time.Now().UnixMilli()}}, []access.Request{{Listed: "shop"}, {Host: "a.test"}}
	for i := range 50 {
		events = append(events, attack.Event{Site: fmt.Sprint("invented", i), Blocked: true, At: time.Now().UnixMilli()})
		requests = append(requests, access.Request{Listed: fmt.Sprint("invented", i)})
	}
	if status, body := p.call(http.MethodPost, link.AttackPath, link.Attacks{Events: events}); status != 200 {
		t.Fatalf("%d %s", status, body)
	}
	stored, err := r.store.Attacks(t.Context(), store.AttackFilter{Limit: 100})
	if err != nil || len(stored) != 1 || len(blocked) != 1 || blocked["shop"] != 1 {
		t.Errorf("%d events, blocked %v, %v", len(stored), blocked, err)
	}
	if status, _ := p.call(http.MethodPost, link.AccessPath, link.Requests{Requests: requests}); status != 200 || len(heard) != 2 {
		t.Errorf("%d, %d requests", status, len(heard))
	}

	health := &machine.Health{}
	for range 10_000 {
		health.Processes = append(health.Processes, machine.Process{Name: "invented"})
	}
	p.call(http.MethodPost, link.ReportPath, link.Report{Machine: health, Sample: &live.Sample{Sites: map[string]live.Site{"shop": {}, "invented": {}}}})
	if all, _ := r.service.Samples(); len(all) != 1 || len(all[0].Sites) != 1 {
		t.Errorf("samples: %+v", all)
	}
	if got, ok := r.service.Machines()["edge"]; !ok || len(got.Processes) != 0 {
		t.Errorf("%v, %d processes", ok, len(got.Processes))
	}
}
