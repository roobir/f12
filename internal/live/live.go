// Package live turns Envoy's counters into the figures on the overview page: requests per
// second and latency per site, and the health of every pool member.
package live

import (
	"context"
	"sync"
	"time"
)

// Site is the traffic of one site over the last interval.
type Site struct {
	PerSecond float64 `json:"perSecond"`
	Errors    float64 `json:"errorsPerSecond"`  // 5xx answers
	Refused   float64 `json:"refusedPerSecond"` // over the request limit; not part of PerSecond
	Listed    float64 `json:"listedPerSecond"`  // from addresses that CrowdSec lists, blocked or only counted
	Millis    float64 `json:"millis"`           // median time to answer
}

// Share is what one host carries of a site.
type Share struct {
	Host      string  `json:"host"` // empty for the control host itself
	PerSecond float64 `json:"perSecond"`
	Errors    float64 `json:"errorsPerSecond"`
}

// Member states as shown to the operator.
const (
	Healthy  = "healthy"
	Draining = "draining"
	Offline  = "offline"
	Failed   = "failed"
)

// Member is one pool member as Envoy sees it.
type Member struct {
	Host    string `json:"host"` // as configured, e.g. a container name
	Address string `json:"address"`
	State   string `json:"state"`
	Active  int    `json:"active"` // requests in progress
}

// Sample is one moment.
type Sample struct {
	At     int64 `json:"at"` // milliseconds
	Engine bool  `json:"engineUp"`
	// Listed counts requests from listed addresses since the proxy started.
	Listed int64 `json:"listed"`
	// ScriptErrors counts requests on which a script failed since the proxy started.
	ScriptErrors int64               `json:"scriptErrors"`
	Sites        map[string]Site     `json:"sites"`
	Pools        map[string][]Member `json:"pools"`
	// Host is where this was measured. Hosts splits the traffic of each site, if several hosts carry traffic.
	Host  string             `json:"host,omitempty"`
	Hosts map[string][]Share `json:"hosts,omitempty"`
}

// Hub takes samples while someone is watching and hands every sample to all viewers.
type Hub struct {
	source func(ctx context.Context) Sample
	every  time.Duration

	mu      sync.Mutex
	viewers map[chan Sample]struct{}
	last    *Sample
	closed  bool
}

// New creates a hub that takes its samples from source.
func New(source func(ctx context.Context) Sample) *Hub {
	return &Hub{source: source, every: time.Second, viewers: map[chan Sample]struct{}{}}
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
	for {
		select {
		case <-ctx.Done():
			h.close()
			return
		case <-tick.C:
		}
		if h.Watched() {
			h.send(h.source(ctx))
		}
	}
}

// Watched reports whether anyone is looking.
func (h *Hub) Watched() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.viewers) == 0 {
		h.last = nil
	}
	return len(h.viewers) > 0
}

func (h *Hub) send(s Sample) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last = &s
	for c := range h.viewers {
		select {
		case c <- s:
		default:
		}
	}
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
