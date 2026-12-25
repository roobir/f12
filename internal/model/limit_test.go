package model

import (
	"strings"
	"testing"
	"time"
)

func TestLimits(t *testing.T) {
	site := func(l *Limit) Site {
		return Site{ID: "s", Name: "s", Kind: KindHTTP, Hostnames: []string{"x.test"}, PoolID: "p", Limit: l}
	}
	withRule := site(nil)
	withRule.Rules = []Rule{{Name: "r", PathKind: "prefix", Path: "/", Action: "deny", Limit: &Limit{1, 1}}}
	tcp := site(&Limit{1, 1})
	tcp.Kind, tcp.Port = KindTCP, 5000
	pool := Pool{ID: "p", Name: "p", Algorithm: "random", Members: []Member{{Address: "app", Port: 80, Weight: 1, State: MemberEnabled}}}
	for name, c := range map[string]struct {
		site Site
		want string
	}{
		"fine":           {site(&Limit{100, 10}), ""},
		"nothing at all": {site(&Limit{0, 10}), "between 1 and"},
		"no time":        {site(&Limit{1, 0}), "1 second to 1 day"},
		"too long":       {site(&Limit{1, 90_000}), "1 second to 1 day"},
		"plain TCP":      {tcp, "decrypts"},
		"a denied path":  {withRule, "go to a pool"},
	} {
		err := (&Config{Sites: []Site{c.site}, Pools: []Pool{pool}}).Validate()
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWait(t *testing.T) {
	for l, want := range map[Limit]time.Duration{{10, 60}: 6 * time.Second, {100, 1}: time.Second, {7, 60}: 9 * time.Second} {
		if got := l.Wait(); got != want {
			t.Errorf("%+v: %s, want %s", l, got, want)
		}
	}
}
