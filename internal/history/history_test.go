package history

import (
	"math"
	"testing"
	"time"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/machine"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
)

func rig(t *testing.T) (*store.Store, *Recorder) {
	t.Helper()
	box, err := secrets.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, t.TempDir(), box)
	return st, New(st, func() map[string]machine.Health { return nil })
}

const start = int64(1_800_000_000) // a full quarter of an hour

// visit lets one site have visitors for some seconds of every minute.
func visit(r *Recorder, from, minutes, busy int64) {
	for at := from; at < from+minutes*60; at += 5 {
		s := live.Sample{At: at * 1000, Sites: map[string]live.Site{"quiet": {}, "busy": {}}}
		if (at-from)%60 < busy {
			s.Sites["busy"] = live.Site{PerSecond: 10, Errors: 1, Millis: 40}
		}
		r.Add(s)
	}
	r.finish(from + minutes*60)
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.02 }

func TestAveragesStayTrue(t *testing.T) {
	st, r := rig(t)
	visit(r, start, 45, 30)
	r.save(t.Context())
	now := time.Unix(start+46*60, 0)
	if err := r.rollUp(t.Context(), now.Unix()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"hour", "day", "week", "quarter"} {
		for _, subject := range []string{SiteSubject("busy"), All} {
			s, err := Range(t.Context(), st, name, subject, now)
			if err != nil || len(s.Points) == 0 {
				t.Fatalf("%s %q: %+v %v", name, subject, s, err)
			}
			for _, p := range s.Points {
				if !near(p.Figures[Requests], 5) || !near(p.Figures[Errors], 0.5) || !near(p.Figures[Millis], 40) {
					t.Errorf("%s %q at %d: %v", name, subject, p.At, p.Figures)
				}
			}
		}
	}
	quiet, err := Range(t.Context(), st, "hour", SiteSubject("quiet"), now)
	if err != nil || len(quiet.Points) != 45 || len(quiet.Points[0].Figures) != 0 {
		t.Errorf("a quiet site has points without figures: %+v %v", quiet, err)
	}
	if _, err := Range(t.Context(), st, "year", All, now); err == nil {
		t.Error("an unknown range is accepted")
	}
}

func TestAPauseIsNoQuietTime(t *testing.T) {
	st, r := rig(t)
	visit(r, start, 10, 60)
	visit(r, start+30*60, 10, 60)
	r.save(t.Context())
	s, err := Range(t.Context(), st, "hour", SiteSubject("busy"), time.Unix(start+45*60, 0))
	if err != nil || len(s.Points) != 20 {
		t.Fatalf("%d points, %v", len(s.Points), err)
	}
	for _, p := range s.Points {
		if !near(p.Figures[Requests], 10) {
			t.Errorf("%d: %v", p.At, p.Figures)
		}
	}
}

func TestOldFiguresGo(t *testing.T) {
	st, r := rig(t)
	visit(r, start, 16, 60)
	r.save(t.Context())
	ctx, later := t.Context(), start+8*24*3600
	if err := r.rollUp(ctx, start+20*60); err != nil {
		t.Fatal(err)
	}
	visit(r, later, 16, 60)
	r.save(ctx)
	if err := r.rollUp(ctx, later+20*60); err != nil {
		t.Fatal(err)
	}
	count := func(step int64) int {
		rows, err := st.Figures(t.Context(), step, All, 0, later*2)
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}
	if m, q := count(minute), count(quarter); m != 16 || q != 2 { // after more than a week, a quarter that was not over is gone
		t.Errorf("%d minutes and %d quarters are left", m, q)
	}
	if err := st.TrimFigures(ctx, minute, 0, 10); err != nil {
		t.Fatal(err)
	}
	if rows, _ := st.AllFigures(ctx, minute, 0, later*2); len(rows) > 10 || len(rows) == 0 {
		t.Errorf("%d rows after a limit of 10", len(rows))
	}
}

func TestBlockedAttacksAndHosts(t *testing.T) {
	st, r := rig(t)
	r.machines = func() map[string]machine.Health {
		return map[string]machine.Health{"edge": {CPU: &machine.CPU{Percent: 12.3456}, Processes: []machine.Process{{Name: machine.Proxy, CPU: 7, Memory: 123_456_789}}}}
	}
	now := time.Now()
	r.look(now)
	r.Block("a", 2)
	r.Block("a", 1)
	r.finish(0)
	r.save(t.Context())
	later := now.Add(2 * time.Minute)
	host, err := Range(t.Context(), st, "hour", HostSubject("edge"), later)
	if err != nil || len(host.Points) != 1 {
		t.Fatalf("%+v %v", host, err)
	}
	if f := host.Points[0].Figures; f[CPU] != 12.35 || f["proxy.cpu"] != 7 || f["proxy.memory"] != 123_500_000 {
		t.Errorf("host %v", f)
	}
	all, err := Range(t.Context(), st, "day", All, later)
	if err != nil || len(all.Points) != 1 || all.Points[0].Figures[Blocked] != 3 {
		t.Errorf("attacks %+v %v", all, err)
	}
	if got := r.Totals()[SiteSubject("a")][Blocked]; got != 3 {
		t.Errorf("total %v", got)
	}
}
