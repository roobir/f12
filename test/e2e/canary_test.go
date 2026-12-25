package e2e

// Sending a small share of the requests to a new version.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestCanaryGetsItsShare(t *testing.T) {
	r := start(t)
	r.put("pools", "old", pool("old", member(t, named(t, "old"))))
	r.put("pools", "new", pool("new", member(t, named(t, "new"))))
	s := site("s", "x.test", "old")
	s.Rules = []model.Rule{{Name: "canary", PathKind: "prefix", Path: "/", Action: "pool", PoolID: "old", CanaryPoolID: "new", CanaryPercent: 25}}
	r.put("sites", "s", s)
	r.commit()
	got := map[string]int{}
	for range 400 {
		_, body := r.get(r.url("x.test", "/"))
		name, _, _ := strings.Cut(body, " ")
		got[name]++
	}
	// 100 expected; outside 50-150 by chance less than once in ten million runs
	if got["new"] < 50 || got["new"] > 150 || got["old"]+got["new"] != 400 {
		t.Errorf("a canary of 25%% got %v", got)
	}
}
