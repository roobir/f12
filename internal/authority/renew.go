package authority

// Renewing what the authority signed, long before it expires.

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/store"
)

const checkEvery = time.Hour

// Run renews in time, until ctx ends.
func (s *Service) Run(ctx context.Context) {
	for {
		s.mu.Lock()
		err := s.renew(ctx)
		s.mu.Unlock()
		if err != nil && ctx.Err() == nil {
			slog.Error("renewing the certificates of the own authority failed; trying again in an hour", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(checkEvery):
		}
	}
}

// renew signs again what is getting old or comes from an earlier authority. The caller holds s.mu.
func (s *Service) renew(ctx context.Context) error {
	own, err := s.own(ctx)
	if err != nil || len(own) == 0 {
		return err
	}
	root, err := s.Get(ctx)
	if err != nil {
		return err
	}
	changed := false
	for _, c := range own {
		if !due(root, c, time.Now()) {
			continue
		}
		if err := s.sign(ctx, root, &c); errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return err
		}
		slog.Info("certificate renewed by the own authority", "names", strings.Join(c.Names, ", "))
		changed = true
	}
	if !changed {
		return nil
	}
	return s.publish(ctx)
}

// due reports whether a certificate is in the last third of its life, or from an earlier authority.
func due(root *Root, c store.Certificate, now time.Time) bool {
	leaf, err := certs.Leaf([]byte(c.Chain))
	if err != nil || !root.Signed(leaf) {
		return true
	}
	if leaf.NotAfter.Equal(root.Cert.NotAfter) {
		return false // it cannot get any longer
	}
	return now.After(leaf.NotAfter.Add(-leaf.NotAfter.Sub(leaf.NotBefore) / 3))
}
