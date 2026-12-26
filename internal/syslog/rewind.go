package syslog

// A write succeeds as soon as this computer has the message, so what was sent shortly before a connection
// broke may never have arrived. F12 sends it again: twice is better than never.

import (
	"slices"
	"time"
)

// giveUp is how long the server may leave data unconfirmed, and rewindBy covers it.
const (
	giveUp   = 20 * time.Second
	rewindBy = 30 * time.Second
)

type past struct {
	at time.Time
	position
}

func (p position) clone() position { p.Open = slices.Clone(p.Open); return p }

// remember keeps where the position was, back to the newest entry that is old enough.
func (f *follower) remember(now time.Time) {
	f.past = append(f.past, past{now, f.at.clone()})
	for len(f.past) > 1 && now.Sub(f.past[1].at) >= rewindBy {
		f.past = f.past[1:]
	}
}

// rewind goes back once for each break.
func (f *follower) rewind() {
	if f.at == nil || len(f.past) == 0 {
		return
	}
	at := f.past[0].clone()
	f.at, f.past, f.changed = &at, nil, true
}
