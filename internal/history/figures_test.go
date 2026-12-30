package history

import (
	"math"
	"testing"
	"time"
)

func TestShort(t *testing.T) {
	for in, want := range map[float64]float64{0: 0, 0.0012345: 0.001235, 12.3456: 12.35, 9999.7: 10000, 123456: 123500, math.NaN(): 0} {
		if got := short(in); got != want {
			t.Errorf("%v: %v", in, got)
		}
	}
}

func TestAClockThatWasWrong(t *testing.T) {
	st, r := rig(t)
	visit(r, 0, 1, 60)                 // like a computer without a clock of its own
	visit(r, start+40*24*3600, 16, 60) // and one that was set wrong
	r.save(t.Context())
	if err := r.rollUp(t.Context(), start+40*24*3600+20*60); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	visit(r, start, 16, 60)
	r.save(t.Context())
	if err := r.rollUp(t.Context(), start+20*60); err != nil { // drops the future
		t.Fatal(err)
	}
	visit(r, start+20*60, 16, 60)
	r.save(t.Context())
	if err := r.rollUp(t.Context(), start+40*60); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); took > 5*time.Second {
		t.Errorf("took %v", took)
	}
	rows, err := st.Figures(t.Context(), quarter, All, 0, start*2)
	if err != nil || len(rows) == 0 || rows[len(rows)-1].At > start+3600 {
		t.Errorf("%d quarters, %v", len(rows), err)
	}
}
