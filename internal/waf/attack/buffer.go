package attack

import (
	"context"
	"log/slog"
	"net/netip"
	"sync"
	"time"
)

// Buffer collects events and passes them on in batches. During a flood it keeps the first ones
// and counts the rest, so an attacker cannot fill the memory or the disk. One visitor gets few places, or
// a simple loop would push the traces of an earlier attack out of the database.
type Buffer struct {
	mu      sync.Mutex
	events  []Event
	dropped int64
	visits  map[string]int // events by visitor in this minute
	minute  int64
	shapes  map[string]bool // that were seen in this minute
}

const (
	bufferSize = 5000
	// MaxBatch is how many events are passed on per second.
	MaxBatch   = 200
	flushEvery = time.Second
	perVisitor = 60 // events per minute
	maxVisits  = 20_000
	maxShapes  = 3000 // per minute
)

// Take adds an event; it never waits. Rules on trial have their own count, so that the same requests
// are kept of both.
func (b *Buffer) Take(e Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if e.IsShape() && !e.Blocked && e.Score == 0 {
		b.takeShape(e)
		return
	}
	if len(b.events) >= bufferSize || b.tooMany(e.Trial+visitor(e.Client)) {
		b.dropped += 1 + e.Dropped
		return
	}
	e.Dropped += b.dropped
	b.dropped = 0
	b.events = append(b.events, e)
}

// takeShape keeps what a request looked like once a minute, and never in place of an attack.
func (b *Buffer) takeShape(e Event) {
	b.nextMinute()
	key := e.Site + " " + e.Method + " " + e.Path
	for _, r := range e.Rules {
		key += " " + r.Value
	}
	if !b.shapes[key] && len(b.shapes) < maxShapes && len(b.events) < bufferSize/2 {
		b.shapes[key] = true
		b.events = append(b.events, e)
	}
}

func (b *Buffer) nextMinute() {
	if now := time.Now().Unix() / 60; now != b.minute || b.visits == nil {
		b.minute, b.visits, b.shapes = now, map[string]int{}, map[string]bool{}
	}
}

func (b *Buffer) tooMany(visitor string) bool {
	b.nextMinute()
	if len(b.visits) >= maxVisits && b.visits[visitor] == 0 {
		visitor = "" // all others share one entry
	}
	b.visits[visitor]++
	return b.visits[visitor] > perVisitor
}

// visitor is what one person controls: an IPv4 address, or a whole IPv6 network.
func visitor(client string) string {
	addr, err := netip.ParseAddr(client)
	if err != nil || addr.Unmap().Is4() {
		return client
	}
	network, _ := addr.Prefix(64) // cannot fail for IPv6
	return network.String()
}

// Run passes batches to send until ctx ends. A batch that fails is tried again.
func (b *Buffer) Run(ctx context.Context, send func(context.Context, []Event) error) {
	tick := time.NewTicker(flushEvery)
	defer tick.Stop()
	failing := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		b.mu.Lock()
		batch := b.events[:min(len(b.events), MaxBatch)]
		b.mu.Unlock()
		if len(batch) == 0 {
			continue
		}
		err := send(ctx, batch)
		if err != nil {
			if !failing && ctx.Err() == nil {
				slog.Warn("firewall events cannot be delivered; trying again", "err", err)
			}
			failing = true
			continue
		}
		failing = false
		b.mu.Lock()
		b.events = append([]Event(nil), b.events[len(batch):]...)
		b.mu.Unlock()
	}
}
