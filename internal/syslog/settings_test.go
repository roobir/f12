package syslog

import "testing"

func TestSettingsThatCannotWork(t *testing.T) {
	s, err := New(t.Context(), open(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Settings){
		"no server": func(n *Settings) { n.Host = "" }, "a URL": func(n *Settings) { n.Host = "https://siem" }, "a port in it": func(n *Settings) { n.Host = "siem:514" },
		"port 0": func(n *Settings) { n.Port = 0 }, "transport": func(n *Settings) { n.Protocol = "http" }, "format": func(n *Settings) { n.Format = "" }, "CA": func(n *Settings) { n.CAPEM = "x" },
	} {
		next := defaults()
		next.Enabled, next.Host = true, "siem.lan"
		change(&next)
		if err := s.Save(t.Context(), next, keep); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
