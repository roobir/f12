package app

import (
	"fmt"
	"testing"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
)

func TestInventedSitesAreDropped(t *testing.T) {
	known := &facts{}
	known.learn(&model.Config{Sites: []model.Site{{ID: "shop"}}, Pools: []model.Pool{{ID: "web"}}})
	sent := live.Sample{Sites: map[string]live.Site{"shop": {PerSecond: 3}}, Pools: map[string][]live.Member{"web": {{Address: "192.0.2.1"}}}}
	for i := range 20_000 {
		sent.Sites[fmt.Sprint("invented", i)], sent.Pools[fmt.Sprint("invented", i)] = live.Site{}, nil
	}
	all := []live.Sample{sent}
	known.keep(all)
	if len(all[0].Sites) != 1 || all[0].Sites["shop"].PerSecond != 3 || len(all[0].Pools) != 1 || len(all[0].Pools["web"]) != 1 {
		t.Errorf("%d sites and %d pools", len(all[0].Sites), len(all[0].Pools))
	}
	if len(sent.Sites) != 20_001 {
		t.Error("the report itself was changed")
	}
}
