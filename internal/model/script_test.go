package model

// Which scripts can be saved.

import (
	"strings"
	"testing"
)

func TestScripts(t *testing.T) {
	const fine = "function envoy_on_request(h)\n\th:headers()\nend"
	for source, want := range map[string]string{
		fine: "", " ": "empty", "x = 1": "needs a function", "\x1bLJ" + fine: "not text", fine + strings.Repeat(" ", maxScript): "longer"} {
		c := &Config{Scripts: []Script{{ID: "x", Name: "x", Source: source}}}
		if err := c.Validate(); (want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%.20q: %v, want %q", source, err, want)
		}
	}
	site := Site{ID: "s", Name: "s", Kind: KindHTTP, Hostnames: []string{"a.test"}, PoolID: "p", ScriptIDs: []string{"x", "x", "gone"}}
	c := &Config{Scripts: []Script{{ID: "x", Name: "x", Source: fine}}, Sites: []Site{site},
		Pools: []Pool{{ID: "p", Name: "p", Algorithm: "random", Members: []Member{{Address: "192.0.2.1", Port: 80, State: MemberEnabled}}}}}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "twice") || !strings.Contains(err.Error(), "no longer exists") {
		t.Error(err)
	}
	if len(c.For(DefaultGroup).Scripts) != 1 || len(c.For("other").Scripts) != 0 {
		t.Error("a host gets the scripts of its own sites")
	}
}
