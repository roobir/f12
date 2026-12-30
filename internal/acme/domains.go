package acme

// Several DNS services at once: which one looks after which domain.

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/challenge"

	"github.com/roobir/f12/internal/model"
)

// maxServices is the number of additional DNS services.
const maxServices = 50

// Service is a DNS service for some domains and everything below them. The provider of the account
// looks after all others.
type Service struct {
	ID       string            `json:"id"` // tells whose secrets to keep when the settings are saved
	Domains  []string          `json:"domains"`
	Provider string            `json:"provider"`
	Fields   map[string]string `json:"fields"`
}

// byDomain asks the service that looks after a name.
type byDomain struct {
	rest     challenge.Provider
	services map[string]challenge.Provider // by domain
}

// provider is the DNS side of an account.
func (a *Account) provider() (challenge.Provider, error) {
	rest, err := makeProvider(a.Provider, a.Fields)
	if err != nil || len(a.Services) == 0 {
		return rest, err
	}
	if len(a.Services) > maxServices {
		return nil, fmt.Errorf("there can be %d DNS providers", maxServices)
	}
	all := byDomain{rest, map[string]challenge.Provider{}}
	ids := map[string]bool{}
	for _, s := range a.Services {
		if s.ID == "" || len(s.Domains) == 0 {
			return nil, errors.New("enter the domains of every additional DNS provider")
		}
		p, err := makeProvider(s.Provider, s.Fields)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.Domains[0], err)
		}
		if ids[s.ID] {
			return nil, errors.New("two DNS providers have the same ID")
		}
		ids[s.ID] = true
		for _, d := range s.Domains {
			if !model.ValidHost(d) || strings.HasPrefix(d, "*") {
				return nil, fmt.Errorf("%q is not a domain such as example.com", d)
			}
			if all.services[d] != nil {
				return nil, fmt.Errorf("%s has two DNS providers", d)
			}
			all.services[d] = p
		}
	}
	return all, nil
}

// of finds the service with the most specific domain.
func (b byDomain) of(name string) challenge.Provider {
	for name = strings.ToLower(strings.TrimSuffix(name, ".")); name != ""; _, name, _ = strings.Cut(name, ".") {
		if p := b.services[name]; p != nil {
			return p
		}
	}
	return b.rest
}

func (b byDomain) Present(ctx context.Context, domain, token, keyAuth string) error {
	return b.of(domain).Present(ctx, domain, token, keyAuth)
}

func (b byDomain) CleanUp(ctx context.Context, domain, token, keyAuth string) error {
	return b.of(domain).CleanUp(ctx, domain, token, keyAuth)
}

// Timeout gives every record as long as the slowest service needs.
func (b byDomain) Timeout() (timeout, interval time.Duration) {
	timeout, interval = 60*time.Second, 2*time.Second
	for _, p := range b.services {
		timeout, interval = slower(p, timeout, interval)
	}
	return slower(b.rest, timeout, interval)
}

// Sequential makes lego prove one name after the other, as some of the services need that.
func (b byDomain) Sequential() time.Duration {
	wait := time.Duration(0)
	for _, p := range append(slices.Collect(maps.Values(b.services)), b.rest) {
		if own, ok := p.(interface{ Sequential() time.Duration }); ok {
			wait = max(wait, own.Sequential())
		}
	}
	return wait
}

// patience is how long an order may take: enough for the slowest DNS service, and some time for the rest.
func (a *Account) patience() time.Duration {
	p, err := a.provider()
	if err != nil {
		return orderLimit // the order will say what is wrong
	}
	timeout, _ := slower(p, 0, 0)
	return max(orderLimit, timeout+orderLimit/2)
}

func slower(p challenge.Provider, timeout, interval time.Duration) (time.Duration, time.Duration) {
	if own, ok := p.(challenge.ProviderTimeout); ok {
		t, i := own.Timeout()
		return max(timeout, t), max(interval, i)
	}
	return timeout, interval
}
