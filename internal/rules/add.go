package rules

// Packs from outside.

import (
	"context"
	"errors"
	"time"

	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/store"
)

// Add checks a pack from outside and starts its trial.
func (s *Service) Add(ctx context.Context, archive []byte) (version string, err error) {
	p, err := rulepack.Read(archive)
	if err != nil {
		return "", invalid("%w", err)
	}
	return s.add(ctx, p, store.RulesFromFile)
}

func (s *Service) add(ctx context.Context, p *rulepack.Pack, source string) (version string, err error) {
	version = p.Manifest.Version
	if err := p.Verify(s.Keys, s.Running, time.Now()); err != nil {
		return version, invalid("%w", err)
	}
	s.changing.Lock()
	defer s.changing.Unlock()
	st, err := s.state(ctx)
	if err != nil {
		return version, err
	}
	if !newer(version, st.Active) {
		return version, invalid("rules %s are not newer than the ones in use (%s)", version, st.Active)
	}
	if have, err := s.find(ctx, version); err == nil {
		if have.Digest != p.Ref().Digest {
			return version, invalid("there are other rules here with the version %s", version)
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return version, err
	} else if err := s.keep(ctx, p, source); err != nil {
		return version, err
	}
	return version, s.stage(ctx, st, version)
}

// newer compares versions that were checked when their pack was read.
func newer(a, b string) bool {
	x, err1 := release.ParseVersion(a)
	y, err2 := release.ParseVersion(b)
	return err1 == nil && err2 == nil && x.Compare(y) > 0
}
