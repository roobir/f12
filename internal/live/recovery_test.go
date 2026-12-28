package live

import (
	"testing"
	"time"
)

func TestARepairedSiteIsForgiven(t *testing.T) {
	up, down := []Member{{State: Healthy}}, []Member{{State: Failed, Fault: &Fault{}}}
	ejected := []Member{{State: Failed}} // answers its check, but gave errors to visitors
	type step struct {
		at, failed int64 // seconds, by the clock of the host
		members    []Member
		settings   string
		want       bool
	}
	away := step{settings: "b"} // the proxy of the host does not run
	for name, steps := range map[string][]step{
		"the server is back": {
			{10, 9, down, "a", true},
			{70, 30, up, "a", false},
			{70, 30, up, "a", false}, // the same report again
			{130, 30, up, "a", false},
			{131, 131, up, "a", true}, // a new error counts
		},
		"other settings": {
			{10, 9, up, "a", true},
			{11, 9, up, "b", false},
			{12, 12, up, "b", false}, // the host may still use the old ones
			{72, 72, up, "b", true},
		},
		"other settings while the host was away": {{10, 9, up, "a", true}, away, {70, 9, up, "b", false}},
		"the check always worked":                {{10, 9, up, "a", true}, {70, 9, up, "a", true}},
		"left out for its errors":                {{10, 9, ejected, "a", true}, {70, 9, up, "a", true}},
		"no news about the pool":                 {{10, 9, down, "a", true}, {70, 9, nil, "a", true}, {80, 9, up, "a", false}},
		"looked up again":                        {{10, 9, down, "a", true}, {70, 9, []Member{{State: Offline}}, "a", true}},
	} {
		r := Recovery{}
		for i, s := range steps {
			report := map[string]Site{"s": {Failing: true, FailedAt: s.failed * 1000}}
			samples := []Sample{{Engine: s.at > 0, At: s.at * 1000, Sites: report, Pools: map[string][]Member{}}}
			if s.members != nil {
				samples[0].Pools["p"] = s.members
			}
			r.Forgive(samples, map[string]SiteFacts{"s": {s.settings, []string{"p"}}})
			if got := samples[0].Sites["s"].Failing; s.at > 0 && got != s.want {
				t.Errorf("%s, step %d: failing %v", name, i, got)
			}
			if !report["s"].Failing {
				t.Errorf("%s: the report of the host was changed", name)
			}
		}
	}
}

func TestEachHostIsForgivenOnItsOwn(t *testing.T) {
	r, now := Recovery{}, time.Now().UnixMilli()
	look := func(first, second Member) []Sample {
		now += 60_000
		out := []Sample{}
		for host, m := range map[string]Member{"one": first, "two": second} {
			out = append(out, Sample{Host: host, Engine: true, At: now, Pools: map[string][]Member{"p": {m}},
				Sites: map[string]Site{"s": {Failing: true, FailedAt: now - 50_000}}})
		}
		r.Forgive(out, map[string]SiteFacts{"s": {"a", []string{"p"}}})
		return out
	}
	down := Member{State: Failed, Fault: &Fault{}}
	look(down, down)
	for _, s := range look(Member{State: Healthy}, down) {
		if s.Sites["s"].Failing != (s.Host == "two") {
			t.Errorf("host %s: failing %v", s.Host, s.Sites["s"].Failing)
		}
	}
}
