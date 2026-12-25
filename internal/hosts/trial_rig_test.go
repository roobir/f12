package hosts

import (
	"net/http"
	"testing"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/live"
)

// pair is a group of two hosts that run "one". Site s has 100 requests per second on both.
type pair struct {
	*rig
	a, b *peer
}

func newPair(t *testing.T) *pair {
	r := newRig(t)
	_, a := r.join(r.invite("a", "default", time.Minute))
	_, b := r.join(r.invite("b", "default", time.Minute))
	p := &pair{r, a, b}
	r.service.Offer(map[string][]byte{"default": []byte("one")})
	p.say(a, "one", 0)
	p.say(b, "one", 0)
	return p
}

func (p *pair) say(who *peer, config string, errorsPerSecond float64) link.Reply {
	return p.report(who, link.Report{EngineUp: true, Config: newOffer([]byte(config)).version,
		Sample: &live.Sample{Sites: map[string]live.Site{"s": {PerSecond: 100, Errors: errorsPerSecond}}}})
}

func (p *pair) report(who *peer, r link.Report) (reply link.Reply) {
	p.Helper()
	if status := who.callInto(http.MethodPost, link.ReportPath, r, &reply); status != http.StatusOK {
		p.Errorf("report: %d", status)
	}
	return reply
}

// runs is what a host is told to run.
func (p *pair) runs(who *peer) string {
	_, body := who.call(http.MethodGet, link.ConfigPath, nil)
	return string(body)
}

func (p *pair) try(watch time.Duration) chan error {
	done := make(chan error, 1)
	go func() {
		done <- p.service.Try(p.Context(), Trial{ByGroup: map[string][]byte{"default": []byte("two")}, Accept: time.Second, Watch: watch,
			Site: func(id string) string { return "site " + id }})
	}()
	for p.runs(p.a) != "two" { // which one is first does not depend on chance
		time.Sleep(5 * time.Millisecond)
	}
	return done
}
