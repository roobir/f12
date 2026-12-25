package machine

// Reading what Linux says about itself. The files are missing on other systems, and then so are the figures.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Where the kernel answers. In a container, the second one is the container's own.
var (
	proc   = "/proc"
	cgroup = "/sys/fs/cgroup"
)

func readTicks() (t ticks, ok bool) {
	line, _, _ := strings.Cut(text(proc, "stat"), "\n")
	f := strings.Fields(line)
	if len(f) < 8 || f[0] != "cpu" {
		return t, false
	}
	for i, field := range f[1:min(len(f), 9)] { // guests, which come after, are part of user time already
		n := number(field)
		t.total += n
		if i != 3 && i != 4 { // idle, and idle while a disk works
			t.busy += n
		}
	}
	t.at = time.Now()
	t.own = time.Duration(value(text(cgroup, "cpu.stat"), "usage_usec")) * time.Microsecond //nolint:gosec // microseconds of processor time stay far below the limit
	return t, true
}

func readMemory() *Space {
	info := text(proc, "meminfo")
	total, free := value(info, "MemTotal:")*1024, value(info, "MemAvailable:")*1024
	if total == 0 {
		return nil
	}
	s := &Space{Used: total - min(free, total), Total: total}
	// Files that Linux keeps in memory only while there is room do not count.
	cached := value(text(cgroup, "memory.stat"), "inactive_file")
	current := number(strings.TrimSpace(text(cgroup, "memory.current")))
	s.Own = current - min(cached, current)
	if limit := number(strings.TrimSpace(text(cgroup, "memory.max"))); limit > 0 && limit < total {
		s.Used, s.Total = s.Own, limit // the container is stopped when it reaches this
	}
	return s
}

func text(dir, name string) string {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return string(raw)
}

// value finds the number behind a name in lines such as "MemTotal: 16 kB".
func value(lines, name string) uint64 {
	for line := range strings.Lines(lines) {
		if f := strings.Fields(line); len(f) > 1 && f[0] == name {
			return number(f[1])
		}
	}
	return 0
}

// number returns 0 for text such as "max".
func number(s string) uint64 {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return n
}
