package live

import (
	"context"
	"testing"
	"time"
)

func TestHubWaitsForMissingFiguresOnlyAtFirst(t *testing.T) {
	taken := int64(0)
	early := func(n int64) bool { return n != 3 }
	h := New(func(context.Context) Sample { taken++; return Sample{At: taken, Early: early(taken)} })
	samples, stop := h.Subscribe()
	defer stop()
	next := func() int64 {
		h.send(h.source(t.Context()))
		select {
		case s := <-samples:
			return s.At
		default:
			return 0
		}
	}
	for i, want := range []int64{0, 0, 3, 0, 0, 0, 0, 0, 9, 10} {
		if got := next(); got != want {
			t.Errorf("sample %d: got %d, want %d", i+1, got, want)
		}
	}
}

func TestHubDoesNotWaitForever(t *testing.T) {
	h := New(func(context.Context) Sample { return Sample{Early: true} })
	h.every = time.Millisecond
	samples, stop := h.Subscribe()
	defer stop()
	go h.Run(t.Context())
	select {
	case <-samples:
	case <-time.After(5 * time.Second):
		t.Error("a host that never sends figures hides those of the others")
	}
}
