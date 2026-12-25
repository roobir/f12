package agent

// The figures about the connection that a host reports.

import (
	"errors"
	"testing"
	"time"

	"github.com/roobir/f12/internal/link"
)

func TestPulse(t *testing.T) {
	at := time.Unix(1_000_000, 0)
	p, lost := &pulse{}, errors.New("lost")
	expect := func(when string, now time.Time, millis float64, missed int) {
		t.Helper()
		var r link.Report
		if p.into(&r, now); r.Millis != millis || r.Missed != missed {
			t.Errorf("%s: %v ms and %d missed, want %v and %d", when, r.Millis, r.Missed, millis, missed)
		}
	}
	expect("before the first report", at, 0, 0)
	p.note(at, at.Add(90*time.Millisecond), nil)
	expect("after opening the connection", at, 0, 0)
	p.note(at, at.Add(2500*time.Microsecond), nil)
	expect("on an open connection", at, 2.5, 0)
	p.note(at, at, lost)
	p.note(at, at.Add(time.Minute), lost)
	expect("after two lost reports", at.Add(time.Minute), 0, 2)
	p.note(at, at.Add(90*time.Millisecond), nil)
	expect("after connecting again", at.Add(time.Minute), 0, 2)
	expect("when the first is forgotten", at.Add(link.MissedWithin+time.Second), 0, 1)
}
