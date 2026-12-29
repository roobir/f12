package base

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var unitOf = regexp.MustCompile(`([A-Za-z0-9@_.\\-]+)\.service(?:/|$)`)

// stale lists services with a program or library in memory that is no longer on the disk. proc is /proc.
func stale(proc string) []string {
	maps, _ := filepath.Glob(filepath.Join(proc, "[0-9]*", "maps")) // the pattern is fine
	var out []string
	for _, path := range maps {
		if !replaced(path) {
			continue
		}
		group, err := os.ReadFile(filepath.Join(filepath.Dir(path), "cgroup"))
		if err != nil {
			continue // it ended meanwhile
		}
		// The first one, as a service can have others inside. "user@" holds the sessions of people who are signed in.
		m := unitOf.FindStringSubmatch(strings.TrimSpace(string(group)))
		if m != nil && !strings.HasPrefix(m[1], "user@") && !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	slices.Sort(out)
	return out
}

// replaced looks for lines such as "7f..-7f.. r-xp ... /usr/lib/x86_64-linux-gnu/libc.so.6 (deleted)".
func replaced(maps string) bool {
	f, err := os.Open(maps)
	if err != nil {
		return false
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		fields := strings.Fields(s.Text())
		if len(fields) < 7 || fields[len(fields)-1] != "(deleted)" || !strings.Contains(fields[1], "x") {
			continue
		}
		if p := fields[5]; strings.HasPrefix(p, "/usr/") || strings.HasPrefix(p, "/lib") {
			return true
		}
	}
	return false
}
