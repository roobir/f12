package acme

// A DNS service whose library asks it something as soon as it is made.

import (
	"context"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
)

// lazy makes the provider for the first record. Otherwise, an outage of this service would also stop
// certificates for domains that other services look after.
type lazy struct {
	get               func() (challenge.Provider, error)
	timeout, interval time.Duration
}

func newLazy(timeout, interval time.Duration, make func() (challenge.Provider, error)) lazy {
	return lazy{sync.OnceValues(make), timeout, interval}
}

func (l lazy) Present(ctx context.Context, domain, token, keyAuth string) error {
	p, err := l.get()
	if err != nil {
		return err
	}
	return p.Present(ctx, domain, token, keyAuth)
}

func (l lazy) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	p, err := l.get()
	if err != nil {
		return err
	}
	return p.CleanUp(ctx, domain, token, keyAuth)
}

func (l lazy) Timeout() (timeout, interval time.Duration) { return l.timeout, l.interval }
