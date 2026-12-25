package launcher

// Settings of the launcher and their defaults.

import (
	"time"
)

// Defaults fills in the timings from the design.
func (o Options) Defaults() Options {
	o.ReadyWithin, o.MigrateWithin, o.Probation = 15*time.Second, 10*time.Minute, 10*time.Minute
	o.MaxStarts, o.StopWithin, o.FirstRetry = 3, 10*time.Second, time.Second
	return o
}
