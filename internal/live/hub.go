package live

// Handing the figures to everybody who looks.

import (
	"context"
	"slices"
	"sync"
	"time"
)

// patience is for how many samples after somebody begins to look early ones are kept back. Other hosts report every 5
// seconds while nobody watches, and those with an older F12 send no figures then.
const patience = 8

// Hub takes samples all the time, more often while someone is watching, and hands every sample to all viewers.
type Hub struct {
	source func(ctx context.Context) Sample
	every  time.Duration
	calm   int // while nobody looks, only one of so many rounds takes a sample
	// Keep gets every sample that viewers would get. Set it before Run.
	Keep func(Sample)

	mu      sync.Mutex
	viewers map[chan Sample]struct{}
	last    *Sample
	past    past
	taken   int // samples since somebody looks
	closed  bool
}

// New creates a hub that takes its samples from source.
func New(source func(ctx context.Context) Sample) *Hub {
	return &Hub{source: source, every: time.Second, calm: 5, viewers: map[chan Sample]struct{}{}}
}

// Subscribe returns samples until stop is called or F12 ends. A slow viewer misses samples.
func (h *Hub) Subscribe() (samples <-chan Sample, stop func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := make(chan Sample, 1)
	if h.closed {
		close(c)
		return c, func() {}
	}
	if h.last != nil {
		c <- *h.last // show something at once
	}
	if len(h.viewers) == 0 {
		h.taken = 0
	}
	h.viewers[c] = struct{}{}
	return c, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.viewers, c)
	}
}

// Run polls until ctx ends.
func (h *Hub) Run(ctx context.Context) {
	tick := time.NewTicker(h.every)
	defer tick.Stop()
	for round := 0; ; round++ {
		select {
		case <-ctx.Done():
			h.close()
			return
		case <-tick.C:
		}
		if h.Watched() || round%h.calm == 0 {
			h.send(h.source(ctx))
		}
	}
}

// Watched reports whether anyone is looking.
func (h *Hub) Watched() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.viewers) > 0
}

func (h *Hub) send(s Sample) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// At first, a missing figure would look like an outage. Later it is one.
	h.taken++
	if s.Early && h.taken <= patience {
		return
	}
	h.last = &s
	h.past.add(s)
	if h.Keep != nil {
		h.Keep(s)
	}
	for c := range h.viewers {
		select {
		case c <- s:
		default:
		}
	}
}

// Past returns the last minutes, oldest first, so that a page does not begin with an empty chart.
func (h *Hub) Past() []Moment {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.past)
}

// Last returns the latest sample, or nil.
func (h *Hub) Last() *Sample {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.last
}

func (h *Hub) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for c := range h.viewers {
		close(c)
		delete(h.viewers, c)
	}
}
