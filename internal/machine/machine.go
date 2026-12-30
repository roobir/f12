// Package machine measures the computer that F12 runs on: processor, memory and disk. In a container,
// Linux shows both the whole machine and the share of the container.
package machine

import (
	"context"
	"runtime"
	"sync"
	"time"
)

const every = 5 * time.Second

// Health is how the machine is doing. Parts that cannot be measured are missing.
type Health struct {
	CPU       *CPU   `json:"cpu,omitempty"`
	Memory    *Space `json:"memory,omitempty"`
	Disk      *Space `json:"disk,omitempty"` // where F12 keeps its data
	StartedAt int64  `json:"startedAt"`      // of F12, in Unix seconds
	// Processes are the parts of F12 that run here, Network what passes the network cards, and Parts what F12 keeps on the disk.
	Processes []Process `json:"processes,omitempty"`
	Network   *Network  `json:"network,omitempty"`
	Parts     []Part    `json:"parts,omitempty"`
	// Connections are open to the proxy now; missing without a proxy.
	Connections *int64 `json:"connections,omitempty"`
}

// CPU is a share of all processors, in percent.
type CPU struct {
	Percent float64 `json:"percent"`
	Own     float64 `json:"own"` // by F12 and its proxy
	Cores   int     `json:"cores"`
}

// Space is memory or disk, in bytes.
type Space struct {
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
	Own   uint64 `json:"own"` // by F12 and its proxy
}

// Percent is how full it is.
func (s Space) Percent() float64 { return 100 * float64(s.Used) / float64(max(s.Total, 1)) }

// Meter measures all the time, because the use of a processor is a difference.
type Meter struct {
	dir     string
	started time.Time

	mu     sync.Mutex
	last   Health
	before ticks
	inner  inner
}

// ticks are counters of processor time.
type ticks struct {
	at          time.Time
	busy, total uint64
	own         time.Duration
}

// New measures the disk that holds dir.
func New(dir string) *Meter {
	m := &Meter{dir: dir, started: time.Now()}
	m.measure()
	return m
}

// Run measures until ctx ends.
func (m *Meter) Run(ctx context.Context) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			m.measure()
		}
	}
}

// Health returns the latest measurement.
func (m *Meter) Health() Health {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.last
}

// Connected notes how many connections the proxy has open; nil means that it does not answer.
func (m *Meter) Connected(n *int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.last.Connections = n
}

func (m *Meter) measure() {
	now, counted := readTicks()
	disk, parts := readDisk(m.dir)
	next := Health{Memory: readMemory(), Disk: disk, Parts: parts, StartedAt: m.started.Unix()}
	m.mu.Lock()
	defer m.mu.Unlock()
	next.Processes, next.Network = m.inner.read(time.Now())
	next.Connections = m.last.Connections
	if counted {
		next.CPU = now.since(m.before)
		m.before = now
	}
	m.last = next
}

// since returns nothing for the first reading.
func (t ticks) since(before ticks) *CPU {
	if before.at.IsZero() || t.total <= before.total || t.busy < before.busy {
		return nil
	}
	cores, passed := runtime.NumCPU(), t.at.Sub(before.at)
	c := &CPU{Percent: 100 * float64(t.busy-before.busy) / float64(t.total-before.total), Cores: cores}
	if own := t.own - before.own; own > 0 && passed > 0 {
		c.Own = min(c.Percent, 100*own.Seconds()/passed.Seconds()/float64(cores))
	}
	return c
}
