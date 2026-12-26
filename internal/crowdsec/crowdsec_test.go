package crowdsec

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/blocklist"
)

func TestFollowsDecisions(t *testing.T) {
	l := newLAPI(t)
	l.full = `{"new":[` + strings.Join([]string{ban("1", "192.0.2.1", "Ip", "3h59m1s"), ban("2", "192.0.2.1", "Ip", "10m0s"), ban("3", "198.51.100.77/24", "Range", "1h0m0s"),
		ban("4", "2001:db8::1", "Ip", "1h0m0s"), ban("5", "0.0.0.0/0", "Range", "1h0m0s"), ban("6", "DE", "Country", "1h0m0s"), ban("7", "nonsense", "Ip", "1h0m0s"),
		strings.Replace(ban("8", "192.0.2.8", "Ip", "1h0m0s"), "ban", "captcha", 1)}, ",") + `],"deleted":[` + ban("90", "192.0.2.1", "Ip", "-5h0m0s") + `]}`
	f := follow(l)
	f.step(t.Context())
	f.want(t, "all decisions", 1, "192.0.2.1/32 198.51.100.0/24 2001:db8::1/128")
	if s := f.Status(); !s.Connected || s.Addresses != 3 || s.LastNews == 0 || s.Problem != "" {
		t.Errorf("status %+v", s)
	}
	f.step(t.Context())
	f.want(t, "no news", 1, f.got[0])

	l.delta = `{"new":[` + ban("9", "203.0.113.9", "Ip", "1h0m0s") + `],"deleted":[` + ban("1", "192.0.2.1", "Ip", "-1s") + `]}`
	f.step(t.Context())
	f.want(t, "one of two blocks for an address deleted", 2, "192.0.2.1/32 198.51.100.0/24 203.0.113.9/32 2001:db8::1/128")
	l.delta = `{"new":[],"deleted":[` + ban("2", "192.0.2.1", "Ip", "-1s") + `]}`
	f.step(t.Context())
	f.want(t, "the other one deleted", 3, "198.51.100.0/24 203.0.113.9/32 2001:db8::1/128")

	l.delta = `{"new":[` + ban("9", "203.0.113.9", "Ip", "1h0m1s") + `]}`
	f.step(t.Context())
	f.want(t, "the same block again", 3, f.got[2])
	l.delta = strings.Replace(l.delta, "1h0m1s", "5h0m0s", 1)
	f.step(t.Context())
	f.want(t, "a longer end", 4, f.got[2])

	brief := ban("10", "203.0.113.10", "Ip", "1h0m0s")
	l.delta = `{"new":[` + brief + `],"deleted":[` + brief + `]}`
	f.step(t.Context())
	f.want(t, "a block that came and went", 4, f.got[2])

	f.server = nil
	f.step(t.Context())
	f.want(t, "switched off", 5, "")
	f.step(t.Context())
	f.want(t, "still off", 5, "")
	if f.Status().On {
		t.Error("shown as on")
	}
}

func TestAnOutageKeepsBlocksAndRepairsThem(t *testing.T) {
	l := newLAPI(t)
	l.down = true
	f := follow(l)
	f.step(t.Context())
	f.want(t, "down from the start", 0, "") // the list from before a restart stays
	l.down, l.full = false, `{"new":[`+ban("1", "192.0.2.1", "Ip", "1h0m0s")+`]}`
	f.step(t.Context())
	l.down = true
	f.step(t.Context())
	f.want(t, "down again", 1, "192.0.2.1/32")
	if s := f.Status(); s.Connected || s.Alert || s.Addresses != 1 || !strings.Contains(s.Problem, "500") {
		t.Errorf("status %+v", s)
	}
	f.failed = time.Now().Add(-2 * alertAfter)
	if !f.Status().Alert {
		t.Error("no alert for a long outage")
	}
	l.down, l.full = false, `{"new":[]}`
	f.step(t.Context())
	f.want(t, "back", 2, "")
	f.fullAt = time.Now().Add(-2 * allEvery)
	f.step(t.Context())
	if got := strings.Join(l.asked, " "); got != "all all all" {
		t.Errorf("asked for %s", got)
	}
}

func TestAServerWithoutAddresses(t *testing.T) {
	l := newLAPI(t)
	l.full = `{"new":[]}`
	f := follow(l)
	f.step(t.Context())
	if f.Status().Empty {
		t.Error("the lists take a while to arrive")
	}
	f.empty = time.Now().Add(-2 * emptyAfter)
	if !f.Status().Empty {
		t.Error("nothing for two days is not worth a word")
	}
	f.fullAt = time.Time{}
	l.full = `{"new":[` + ban("1", "192.0.2.1", "Ip", "1h0m0s") + `]}`
	f.step(t.Context())
	if f.Status().Empty {
		t.Error("still empty with an address")
	}
}

func TestSettingsWithoutKey(t *testing.T) {
	problem, published := errors.New("no key"), 0
	s := New(func(context.Context) (*Server, error) { return nil, problem }, func(blocklist.List) { published++ })
	s.step(t.Context())
	if s.Status().Problem != "no key" || published != 0 {
		t.Errorf("status %+v, published %d times", s.Status(), published)
	}
	problem = nil // switched off instead
	s.step(t.Context())
	if s.Status() != (Status{}) || published != 1 {
		t.Errorf("off: status %+v, published %d times", s.Status(), published)
	}
}

func TestCheck(t *testing.T) {
	l := newLAPI(t)
	for want, s := range map[string]Server{
		"":                       {URL: l.URL, Key: "key"},
		"does not accept":        {URL: l.URL, Key: "other"},
		"status 404":             {URL: l.URL + "/elsewhere", Key: "key"},
		"did not answer":         {URL: "http://127.0.0.1:1", Key: "key"},
		"no PEM certificate":     {URL: l.URL, Key: "key", CAPEM: "x"},
		"address of CrowdSec is": {URL: "http://a b", Key: "key"},
	} {
		err := Check(t.Context(), s)
		if (want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
	if len(l.asked) != 0 {
		t.Error("a test takes decisions away from the stream")
	}
}
