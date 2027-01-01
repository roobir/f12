package resolver

import "testing"

func TestNoAAAA(t *testing.T) {
	for _, c := range []struct {
		config, environment string
		want                bool
	}{
		{"nameserver 192.0.2.53\noptions edns0 trust-ad no-aaaa\n", "", true},
		{"options ndots:0\noptions\tno-aaaa", "", true},
		{"", "ndots:1 no-aaaa", true},
		{"nameserver 192.0.2.53\noptions edns0\n", "ndots:1", false},
		{"# options no-aaaa\nsearch no-aaaa\n", "", false},
	} {
		if got := noAAAA(c.config, c.environment); got != c.want {
			t.Errorf("%q %q: %v", c.config, c.environment, got)
		}
	}
}
