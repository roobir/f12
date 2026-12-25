package model

import "time"

// Limit is how many requests one visitor may send. The allowance refills evenly over the time, so
// a visitor may use all of it at once and then continues at the average rate.
type Limit struct {
	Requests int `json:"requests"`
	Seconds  int `json:"seconds"`
}

const (
	maxLimitRequests = 1_000_000
	maxLimitSeconds  = 24 * 60 * 60
)

func (l *Limit) validate(k checker, field, prefix string) {
	if l == nil {
		return
	}
	k.check(l.Requests >= 1 && l.Requests <= maxLimitRequests, field, "%sallow between 1 and %d requests", prefix, maxLimitRequests)
	k.check(l.Seconds >= 1 && l.Seconds <= maxLimitSeconds, field, "%sthe time of a limit must be 1 second to 1 day", prefix)
}

// Wait is how long a visitor who used everything waits for the next request, in whole seconds.
func (l *Limit) Wait() time.Duration {
	return time.Duration((l.Seconds+l.Requests-1)/l.Requests) * time.Second
}
