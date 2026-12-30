package live

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestPastKeepsTheLastMinutes(t *testing.T) {
	var p past
	for second := range int64(1000) {
		p.add(Sample{At: second * 1000})
	}
	if len(p) != 61 || p[60].At-p[0].At != pastLength.Milliseconds() {
		t.Errorf("%d moments over %d ms", len(p), p[len(p)-1].At-p[0].At)
	}
	if p.add(Sample{At: 5}); len(p) != 1 {
		t.Errorf("%d moments after the clock went back", len(p))
	}
}

func TestHubMeasuresWhileNobodyLooks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var taken atomic.Int64
		h := New(func(context.Context) Sample { taken.Add(1); return Sample{At: time.Now().UnixMilli()} })
		ctx, cancel := context.WithCancel(t.Context())
		go h.Run(ctx)
		time.Sleep(time.Minute + time.Second/2)
		if taken.Load() != 12 || len(h.Past()) != 12 {
			t.Errorf("%d samples and %d moments in a quiet minute", taken.Load(), len(h.Past()))
		}
		samples, stop := h.Subscribe()
		if len(samples) != 1 {
			t.Error("somebody who begins to look has to wait")
		}
		time.Sleep(10 * time.Second)
		if taken.Load() != 22 {
			t.Errorf("%d samples after ten seconds with a viewer", taken.Load())
		}
		stop()
		cancel()
		synctest.Wait()
	})
}
