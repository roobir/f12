package machine

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// process writes what the kernel says about one.
func process(t *testing.T, name string, pid, parent, ticks, kilobytes int) {
	t.Helper()
	dir := filepath.Join(proc, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "status", "Name:\t"+name+"\nPid:\t"+strconv.Itoa(pid)+"\nPPid:\t"+strconv.Itoa(parent)+"\nVmRSS:\t"+strconv.Itoa(kilobytes)+" kB\n")
	write(t, dir, "stat", strconv.Itoa(pid)+" (a (strange) name) S "+strconv.Itoa(parent)+" 0 0 0 0 0 0 0 0 0 "+strconv.Itoa(ticks)+" 0 0 0\n")
}

func TestProcessesAndNetwork(t *testing.T) {
	proc = t.TempDir()
	self, now := os.Getpid(), time.Now()
	if err := os.Mkdir(filepath.Join(proc, "net"), 0o700); err != nil {
		t.Fatal(err)
	}
	network := func(in, out string) {
		write(t, filepath.Join(proc, "net"), "dev", "Inter-| Receive\n face |bytes\n    lo: 9 0 0 0 0 0 0 0 9 0\n  eth0:"+in+" 0 0 0 0 0 0 0 "+out+" 0\n")
	}
	process(t, launcherName, 1, 0, 5, 10)
	process(t, "3", self, 1, 100, 50) // from memory, so its name is no help
	process(t, "envoy", 999_991, 1, 1000, 90)
	process(t, "envoy", 999_992, 2, 1000, 90) // of somebody else
	network("1000", "2000")
	i := inner{}
	if list, n := i.read(now); len(list) != 3 || n != nil || list[0].CPU != 0 {
		t.Fatalf("first reading %+v %+v", list, n)
	}
	process(t, "envoy", 999_991, 1, 1050, 90)
	network("6000", "12000")
	list, n := i.read(now.Add(5 * time.Second))
	if len(list) != 3 || list[0] != (Process{Proxy, 10, 90 << 10}) || list[1].Name != Control || list[2].Name != Launcher {
		t.Errorf("%+v", list)
	}
	if n == nil || *n != (Network{In: 1000, Out: 2000}) {
		t.Errorf("%+v", n)
	}
	process(t, "zsh", 1, 0, 5, 10)
	if list, _ := i.read(now); len(list) != 1 {
		t.Errorf("without a launcher there is only this process: %+v", list)
	}
}

func TestPartsOfTheDisk(t *testing.T) {
	proc, cgroup = t.TempDir(), t.TempDir()
	dir := t.TempDir()
	for name, size := range map[string]int{"f12.db": 1, "f12.db-wal": 2, "events.db": 4, "history.db": 8, "secret": 16} {
		write(t, dir, name, string(make([]byte, size)))
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "bin"), "f12-0.1.7", string(make([]byte, 32)))
	want := map[string]uint64{Settings: 3, Attacks: 4, Figures: 8, Programs: 32, Other: 16}
	got := partsOf(dir)
	for name, size := range want {
		if got[name] != size {
			t.Errorf("%s: %d instead of %d", name, got[name], size)
		}
	}
}
