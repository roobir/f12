// Package rules manages the firewall rules: where new ones come from, their trial beside the ones in
// use, and going back. Every pack is kept in the database, which all hosts get it from.
package rules

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/schemas"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf"
)

// ErrInvalid marks problems that the administrator can solve.
var ErrInvalid = errors.New("invalid")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, args...)...)
}

// Controller switches all proxies; see package control.
type Controller interface {
	UseRules(ctx context.Context, rules waf.Installation, save func(context.Context) error) error
	Active() (*store.Snapshot, string)
}

// Options say where things are.
type Options struct {
	Store   *store.Store
	Feed    *feed.Feed
	Keys    []ed25519.PublicKey
	Running release.Version
	Image   string // directory with the rules in the container image
	Dir     string // where this host keeps packs, see rulepack.Dir
	Socket  string // where the filter reports attacks
}

// Service is the one place that changes the rules.
type Service struct {
	Options
	Control Controller // set before anything but Installation is called

	changing sync.Mutex // one change at a time; they can take seconds
	fresh    string     // rules that came with a new image and wait for their trial

	mu      sync.Mutex // guards the fields below, for a moment only
	known   map[string]*details
	offered *rulepack.Pack
	problem string
	patches *patch.Catalogue
}

// New finds out which rules are in use. On the first start these are the ones from the image.
func New(ctx context.Context, opt Options) (*Service, error) {
	s := &Service{Options: opt, known: map[string]*details{}}
	s.openPatches(ctx)
	image, err := rulepack.FromDir(opt.Image, rulepack.Manifest{})
	if err != nil {
		slog.Warn("the attack filter is not available", "err", err)
		s.Image = ""
		return s, nil
	}
	st, err := s.Store.RuleState(ctx)
	if errors.Is(err, store.ErrNotFound) {
		if err := s.keep(ctx, image, store.RulesFromImage); err != nil {
			return nil, err
		}
		return s, s.Store.SetRuleState(ctx, store.RuleState{Active: image.Manifest.Version})
	} else if err != nil {
		return nil, err
	}
	// Rules of a new image get a trial like all others.
	if version := image.Manifest.Version; newer(version, st.Active) && (st.Staged == "" || newer(version, st.Staged)) {
		if _, err := s.find(ctx, version); errors.Is(err, store.ErrNotFound) {
			s.fresh = version
			return s, s.keep(ctx, image, store.RulesFromImage)
		} else if err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Installation puts the packs in use on the disk of this host.
func (s *Service) Installation(ctx context.Context) (waf.Installation, error) {
	if s.Image == "" {
		return waf.Installation{}, nil
	}
	st, err := s.Store.RuleState(ctx)
	if err != nil {
		return waf.Installation{}, err
	}
	return s.installation(ctx, *st)
}

func (s *Service) installation(ctx context.Context, st store.RuleState) (waf.Installation, error) {
	out := waf.Installation{Socket: s.Socket, Patches: s.Patches(), Schemas: schemas.Dir(s.Dir)}
	var err error
	if out.Active, err = s.install(ctx, st.Active); err != nil || st.Staged == "" {
		return out, err
	}
	out.Staged, err = s.install(ctx, st.Staged)
	return out, err
}

func (s *Service) install(ctx context.Context, version string) (rulepack.Installed, error) {
	p, err := s.pack(ctx, version)
	if err != nil {
		return rulepack.Installed{}, fmt.Errorf("firewall rules %s: %w", version, err)
	}
	return p.Install(s.Dir)
}

func (s *Service) pack(ctx context.Context, version string) (*rulepack.Pack, error) {
	archive, err := s.Store.RulepackArchive(ctx, version)
	if err != nil {
		return nil, err
	}
	return rulepack.Read(archive)
}

func (s *Service) keep(ctx context.Context, p *rulepack.Pack, source string) error {
	archive, err := p.Archive()
	if err != nil {
		return err
	}
	ref := p.Ref()
	return s.Store.AddRulepack(ctx, store.Rulepack{Version: ref.Version, Digest: ref.Digest, Source: source}, archive)
}

func (s *Service) find(ctx context.Context, version string) (*store.Rulepack, error) {
	list, err := s.Store.Rulepacks(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range list {
		if p.Version == version {
			return &p, nil
		}
	}
	return nil, store.ErrNotFound
}
