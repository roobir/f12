package live

import (
	"testing"
	"time"
)

func TestFailingNeedsSeveralFailuresInARow(t *testing.T) {
	o, now := outcomes{}, time.Now()
	for i, step := range []struct {
		total, gateway int64
		after          time.Duration
		want           bool
	}{
		{100, 100, 0, false}, // from before the first look
		{102, 102, time.Second, false},
		{103, 103, time.Second, true},
		{103, 103, time.Minute, true}, // nobody came since
		{104, 103, time.Second, false},
		{107, 106, time.Second, true},
		{107, 106, forgetAfter, false}, // long ago
		{3, 3, time.Second, true},      // Envoy was restarted and counts from zero
		{9, 7, time.Second, false},
	} {
		now = now.Add(step.after)
		o.update(reading{at: now, sites: map[string]counters{"s": {total: step.total, gateway: step.gateway}}})
		if _, got := o.failing("s", now); got != step.want {
			t.Errorf("step %d: failing %v", i, got)
		}
	}
	o.update(reading{at: now})
	if len(o) != 0 {
		t.Error("a site that is gone must be forgotten")
	}
}

func TestWithoutAHealthCheckNobodyIsHealthy(t *testing.T) {
	s := Sample{Pools: map[string][]Member{"a": {{State: Healthy}, {State: Draining}, {State: Failed}}, "b": {{State: Healthy}}}}
	s.MarkUnchecked(func(id string) bool { return id == "b" })
	for i, want := range []string{Unchecked, Draining, Failed} {
		if got := s.Pools["a"][i].State; got != want {
			t.Errorf("member %d is %s, want %s", i, got, want)
		}
	}
	if s.Pools["b"][0].State != Healthy {
		t.Error("a checked member must stay healthy")
	}
}
