package acme

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-acme/lego/v5/challenge/dns01"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/store"
)

const (
	checkEvery = time.Minute
	// An order may take this long, and longer with a DNS service that is slow to show new records.
	orderLimit = 10 * time.Minute
	// Let's Encrypt allows five failures per name and hour, so retries start slowly.
	firstRetry, lastRetry = 15 * time.Minute, 12 * time.Hour
)

// Manager issues waiting certificates and renews the ones that are getting old.
type Manager struct {
	store   *store.Store
	publish func(context.Context) error // sends new certificates to the proxy
	wake    chan struct{}

	// Replaced by tests that use a private certificate authority.
	httpClient       *http.Client
	challengeOptions []dns01.ChallengeOption
}

// NewManager creates a manager; publish is called after every issued certificate.
func NewManager(s *store.Store, publish func(context.Context) error) *Manager {
	return &Manager{store: s, publish: publish, wake: make(chan struct{}, 1)}
}

// Retry orders a certificate again now, without waiting for the next attempt.
func (m *Manager) Retry(ctx context.Context, id string) error {
	c, err := m.find(ctx, id)
	if err != nil {
		return err
	}
	c.RetryAt = 0
	defer m.Wake()
	return m.store.PutCertificate(ctx, c)
}

func (m *Manager) find(ctx context.Context, id string) (store.Certificate, error) {
	list, err := m.store.Certificates(ctx)
	if err != nil {
		return store.Certificate{}, err
	}
	for _, c := range list {
		if c.ID == id && c.Source == store.SourceACME {
			return c, nil
		}
	}
	return store.Certificate{}, store.ErrNotFound
}

// Wake makes the manager look for work now.
func (m *Manager) Wake() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Run issues and renews until ctx ends.
func (m *Manager) Run(ctx context.Context) {
	for {
		if err := m.check(ctx); err != nil && ctx.Err() == nil {
			slog.Error("certificate check failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-m.wake:
		case <-time.After(checkEvery):
		}
	}
}

func (m *Manager) check(ctx context.Context) error {
	list, err := m.store.Certificates(ctx)
	if err != nil {
		return err
	}
	for _, c := range list {
		if c.Source != store.SourceACME || !due(c, time.Now()) || ctx.Err() != nil {
			continue
		}
		if err := m.issue(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// due reports whether a certificate needs an order: never issued, or in the last third of its life.
func due(c store.Certificate, now time.Time) bool {
	if now.Unix() < c.RetryAt {
		return false
	}
	leaf, err := certs.Leaf([]byte(c.Chain))
	if err != nil {
		return true
	}
	life := leaf.NotAfter.Sub(leaf.NotBefore)
	return now.After(leaf.NotAfter.Add(-life / 3))
}

// issue runs one order. A failed order is recorded on the certificate and is not an error here.
func (m *Manager) issue(ctx context.Context, c store.Certificate) error {
	a, err := m.Account(ctx)
	if err != nil {
		return err
	}
	slog.Info("ordering certificate", "names", c.Names)
	order, cancel := context.WithTimeout(ctx, a.patience())
	defer cancel()
	pair, err := m.obtain(order, a, c.Names, c.KeyKind)
	if ctx.Err() != nil {
		return ctx.Err() // F12 is stopping; that is not the certificate's fault
	}
	if _, found := m.find(ctx, c.ID); errors.Is(found, store.ErrNotFound) {
		return nil // someone deleted it in the meantime; saving would bring it back
	}
	if err != nil {
		wait := min(firstRetry<<min(c.Failures, 10), lastRetry)
		c.Failures++
		c.LastError, c.RetryAt = err.Error(), time.Now().Add(wait).Unix()
		slog.Error("certificate order failed", "names", c.Names, "retry in", wait, "err", err)
		return m.store.PutCertificate(ctx, c)
	}
	c.Status, c.NotAfter, c.Chain = store.CertReady, pair.Leaf.NotAfter.Unix(), string(pair.Chain)
	c.Failures, c.LastError, c.RetryAt = 0, "", 0
	if err := m.store.SaveIssued(ctx, c, pair.Key); err != nil {
		return err
	}
	slog.Info("certificate issued", "names", c.Names, "expires", pair.Leaf.NotAfter.Format(time.DateOnly))
	if err := m.publish(ctx); err != nil {
		return fmt.Errorf("the new certificate is stored but not live yet: %w", err)
	}
	return nil
}
