package machine

// Reading processor, memory and disk from prepared files.

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMeasure(t *testing.T) {
	proc, cgroup = t.TempDir(), t.TempDir()
	data := t.TempDir()
	write(t, data, "f12.db", "12345")
	write(t, proc, "stat", "cpu  100 0 100 700 100 0 0 0 50 0\ncpu0 1 1 1 1\n")
	write(t, proc, "meminfo", "MemTotal:  1000 kB\nMemFree: 1 kB\nMemAvailable:   400 kB\n")
	m := New(data)
	if h := m.Health(); h.CPU != nil || h.Memory.Percent() != 60 || h.Disk == nil || h.Disk.Own != 5 {
		t.Fatalf("%+v %+v %+v", h.CPU, h.Memory, h.Disk)
	}
	write(t, proc, "stat", "cpu  120 0 105 760 115 0 0 0 50 0\n")
	write(t, cgroup, "memory.current", "3000\n")
	write(t, cgroup, "memory.stat", "anon 1\ninactive_file 1000\n")
	write(t, cgroup, "memory.max", "8000\n")
	m.measure()
	h := m.Health()
	if h.CPU == nil || h.CPU.Percent != 25 {
		t.Errorf("processor %+v", h.CPU)
	}
	if *h.Memory != (Space{Used: 2000, Total: 8000, Own: 2000}) {
		t.Errorf("a limit of the container comes first: %+v", h.Memory)
	}
	write(t, cgroup, "memory.max", "max\n")
	if s := readMemory(); s.Total != 1000*1024 || s.Own != 2000 {
		t.Errorf("without a limit: %+v", s)
	}
}

func TestShareOfTheProcessor(t *testing.T) {
	start := time.Now()
	a := ticks{at: start, busy: 10, total: 100}
	b := ticks{at: start.Add(time.Second), busy: 60, total: 200, own: time.Hour}
	if c := b.since(a); c.Percent != 50 || c.Own != 50 {
		t.Errorf("a part is never more than the whole: %+v", c)
	}
	if a.since(b) != nil || a.since(ticks{}) != nil {
		t.Error("counters that start again give no figure")
	}
}

func TestElsewhere(t *testing.T) {
	proc, cgroup = t.TempDir(), t.TempDir()
	if h := New("/does/not/exist").Health(); h.CPU != nil || h.Memory != nil || h.Disk != nil {
		t.Errorf("%+v", h)
	}
}
