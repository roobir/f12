package machine

// What is inside F12: its processes, and its traffic on the network cards. Linux only counts, so rates need two readings.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The processes of F12.
const (
	Proxy    = "proxy"    // Envoy with the attack filter
	Control  = "f12"      // this program
	Launcher = "launcher" // starts both
)

const (
	launcherName = "f12-launcher"
	perSecond    = 100 // USER_HZ, which is the same on every processor type that F12 runs on
)

// Process is one part of F12.
type Process struct {
	Name   string  `json:"name"`
	CPU    float64 `json:"cpu"` // percent of one processor
	Memory uint64  `json:"memory"`
}

// Network is the traffic in bytes per second.
type Network struct {
	In  float64 `json:"in"`
	Out float64 `json:"out"`
}

// inner remembers the reading before.
type inner struct {
	at      time.Time
	used    map[int]uint64 // processor time by process ID
	in, out uint64
}

func (i *inner) read(now time.Time) ([]Process, *Network) {
	passed, next := now.Sub(i.at).Seconds(), inner{at: now, used: map[int]uint64{}}
	processes := []Process{}
	for _, p := range family(os.Getpid()) {
		used, memory := usage(p.pid)
		if memory == 0 {
			continue // it has just ended
		}
		next.used[p.pid] = used
		cpu := 0.0
		if before, known := i.used[p.pid]; known && used > before && passed > 0 {
			cpu = 100 * float64(used-before) / perSecond / passed
		}
		processes = append(processes, Process{Name: p.name, CPU: cpu, Memory: memory})
	}
	var network *Network
	var ok bool
	if next.in, next.out, ok = traffic(); ok && !i.at.IsZero() && passed > 0 && next.in >= i.in && next.out >= i.out {
		network = &Network{In: float64(next.in-i.in) / passed, Out: float64(next.out-i.out) / passed}
	}
	*i = next
	return processes, network
}

type member struct {
	name string
	pid  int
}

// family finds this process, and the launcher and proxy around it. The name of this one can be anything, because an
// update runs from memory.
func family(self int) []member {
	name, parent := status(self)
	if name == "" {
		return nil
	}
	out := []member{{Control, self}}
	if name, _ := status(parent); name != launcherName {
		return out // started by hand
	}
	entries, err := os.ReadDir(proc)
	if err != nil {
		return out
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == self {
			continue
		}
		if name, above := status(pid); above == parent && strings.HasPrefix(name, "envoy") {
			out = append([]member{{Proxy, pid}}, out...)
		}
	}
	return append(out, member{Launcher, parent})
}

func status(pid int) (name string, parent int) {
	lines := text(filepath.Join(proc, strconv.Itoa(pid)), "status")
	for line := range strings.Lines(lines) {
		if rest, ok := strings.CutPrefix(line, "Name:"); ok {
			name = strings.TrimSpace(rest)
			break
		}
	}
	return name, int(value(lines, "PPid:")) //nolint:gosec // a process ID
}

// usage returns the processor time and the memory of a process.
func usage(pid int) (cpu, memory uint64) {
	dir := filepath.Join(proc, strconv.Itoa(pid))
	stat := text(dir, "stat")
	f := strings.Fields(stat[strings.LastIndex(stat, ")")+1:]) // the name before it can contain spaces
	if len(f) < 13 {
		return 0, 0
	}
	return number(f[11]) + number(f[12]), value(text(dir, "status"), "VmRSS:") * 1024
}

// traffic adds up the network cards, without the one that a machine uses to talk to itself.
func traffic() (in, out uint64, ok bool) {
	for line := range strings.Lines(text(proc, "net/dev")) {
		name, rest, found := strings.Cut(line, ":")
		f := strings.Fields(rest)
		if !found || len(f) < 9 || strings.TrimSpace(name) == "lo" {
			continue
		}
		in, out, ok = in+number(f[0]), out+number(f[8]), true
	}
	return in, out, ok
}
