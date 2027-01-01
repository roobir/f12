package resolver

import (
	"os"
	"slices"
	"strings"
)

const file = "/etc/resolv.conf"

// NoAAAA reports whether this computer uses the DNS option no-aaaa. With it, the C library of Debian 13 has a flaw that a DNS answer
// can reach.
func NoAAAA() bool {
	raw, err := os.ReadFile(file)
	return err == nil && noAAAA(string(raw), os.Getenv("RES_OPTIONS"))
}

func noAAAA(config, environment string) bool {
	const option = "no-aaaa"
	if slices.Contains(strings.Fields(environment), option) {
		return true
	}
	for line := range strings.Lines(config) {
		if words := strings.Fields(line); len(words) > 1 && words[0] == "options" && slices.Contains(words[1:], option) {
			return true
		}
	}
	return false
}
