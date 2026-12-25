package auth

import (
	"sync"
	"time"
)

// Limiter slows guessing of passwords and codes, per client address and per account name.
type Limiter struct {
	Now func() time.Time // for tests

	mu   sync.Mutex
	seen map[string]*attempts
}

type attempts struct {
	failed int
	until  time.Time
}

// NewLimiter returns an empty limiter.
func NewLimiter() *Limiter { return &Limiter{Now: time.Now, seen: map[string]*attempts{}} }

const freeAttempts, maxWait = 5, 5 * time.Minute

// Attempt returns how long the caller must still wait. If that is 0 it counts a failure right away,
// which Succeeded takes back: many guesses at the same moment then cannot all slip through before
// the first one is found wrong. After five failures the wait doubles each time, up to five minutes.
func (l *Limiter) Attempt(keys ...string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	var wait time.Duration
	for _, k := range keys {
		if a := l.seen[k]; a != nil {
			wait = max(wait, a.until.Sub(l.Now()))
		}
	}
	if wait > 0 {
		return wait
	}
	l.tidy()
	for _, k := range keys {
		a := l.seen[k]
		if a == nil {
			a = &attempts{}
			l.seen[k] = a
		}
		a.failed++
		a.wait(l.Now())
	}
	return 0
}

// Failed starts the wait anew, now that the answer is known. Checking a password takes a while on
// a small machine, and that time should not count.
func (l *Limiter) Failed(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		if a := l.seen[k]; a != nil {
			a.wait(l.Now())
		}
	}
}

func (a *attempts) wait(from time.Time) {
	a.until = from
	if over := a.failed - freeAttempts; over >= 0 {
		a.until = a.until.Add(min(maxWait, time.Second<<min(over, 10)))
	}
}

// tidy bounds the memory that a distributed attack can take. The caller holds l.mu.
func (l *Limiter) tidy() {
	if len(l.seen) <= 10000 {
		return
	}
	for k, a := range l.seen {
		if l.Now().Sub(a.until) > maxWait {
			delete(l.seen, k)
		}
	}
}

// Succeeded clears the history.
func (l *Limiter) Succeeded(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		delete(l.seen, k)
	}
}
