package live

// Figures of several hosts together.

import (
	"slices"
	"testing"
)

func TestMergeAddsUpHosts(t *testing.T) {
	one := Sample{Host: "edge", Engine: true, Sites: map[string]Site{"s": {PerSecond: 30, Errors: 1, Millis: 10}},
		Pools: map[string][]Member{"p": {{Host: "app", Address: "192.0.2.1:80", State: Healthy, Active: 2}}}}
	two := Sample{Sites: map[string]Site{"s": {PerSecond: 10, Errors: 2, Millis: 50}, "idle": {Millis: 7}},
		Pools: map[string][]Member{"p": {{Host: "app", Address: "192.0.2.1:80", State: Failed, Active: 3}, {Host: "app", Address: "192.0.2.0:80", State: Healthy}}}}
	got := Merge([]Sample{one, two})
	if !got.Engine || got.Sites["s"] != (Site{PerSecond: 40, Errors: 3, Millis: 20}) || got.Sites["idle"].Millis != 7 {
		t.Errorf("sites %+v", got.Sites)
	}
	if h := got.Hosts["s"]; !slices.Equal(h, []Share{{"", 10, 2}, {"edge", 30, 1}}) || len(got.Hosts["idle"]) != 1 {
		t.Errorf("hosts %+v", got.Hosts)
	}
	if alone := Merge([]Sample{one}); alone.Hosts != nil {
		t.Errorf("a single host needs no split: %+v", alone.Hosts)
	}
	p := got.Pools["p"]
	if len(p) != 2 || p[0].Address != "192.0.2.0:80" || p[1].State != Failed || p[1].Active != 5 {
		t.Errorf("members %+v", p)
	}
	if one.Pools["p"][0].Active != 2 {
		t.Error("merging changed a host's own figures")
	}
	if none := Merge(nil); none.Engine || none.Sites == nil || none.Pools == nil {
		t.Errorf("without hosts: %+v", none)
	}
}
