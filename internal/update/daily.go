package update

// Looking for new versions without being asked. It never installs anything.

import (
	"context"
	"log/slog"
	"time"

	"github.com/roobir/f12/internal/feed"
)

const (
	firstLook = 2 * time.Minute // after a start, so that a restart loop does not ask all the time
	askAgain  = time.Hour       // whether it is time; the look itself is once a day
	lookEvery = 24 * time.Hour
)

// Latest returns what the last look found, or nil if there was none yet.
func (u *Updater) Latest() *Offer {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.offer
}

// Daily looks once a day while on says yes, and tells found about the result.
func (u *Updater) Daily(ctx context.Context, on func(context.Context) bool, found func(context.Context, *Offer)) {
	var last time.Time
	for wait := firstLook; ; wait = askAgain {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if time.Since(last) < lookEvery || !on(ctx) {
			continue
		}
		offer, err := u.look(ctx)
		if err != nil { // many hosts have no way out to the internet; the next hour tries again
			slog.Info("could not look for a new version of F12", "err", err)
			continue
		}
		last = time.Now()
		found(ctx, offer)
	}
}

func (u *Updater) look(ctx context.Context) (*Offer, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.check(ctx, feed.Hourly)
}
