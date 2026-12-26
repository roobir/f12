package rules

// New rules from the release feed.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/store"
)

// Tag comes before the version in the names of published packs.
const Tag = "rules-"

// FileName is the name of a published pack.
func FileName(version string) string { return "f12-rules-" + version + ".tar.gz" }

// Offer is the newest pack in the feed. Version is empty if there is nothing newer.
type Offer struct {
	Version   string `json:"version,omitempty"`
	Changelog string `json:"changelog,omitempty"`
	Urgent    bool   `json:"urgent,omitempty"`
}

// Check looks for rules that are newer than those in use or on trial, because a person asks.
func (s *Service) Check(ctx context.Context) (*Offer, error) {
	st, err := s.state(ctx)
	if err != nil {
		return nil, err
	}
	releases, err := s.Feed.Releases(ctx, feed.Asked)
	if err != nil {
		return nil, fmt.Errorf("look for new rules: %w", err)
	}
	best, address := st.Active, ""
	if newer(st.Staged, best) {
		best = st.Staged
	}
	for _, r := range releases {
		if version, ok := strings.CutPrefix(r.Tag, Tag); ok && newer(version, best) {
			best, address = version, r.Assets[FileName(version)]
		}
	}
	if best == st.Active || best == st.Staged {
		return &Offer{}, nil
	}
	p, err := s.download(ctx, best, address)
	if err != nil {
		return nil, fmt.Errorf("rules %s: %w", best, err)
	}
	return &Offer{Version: best, Changelog: p.Manifest.Changelog, Urgent: p.Manifest.Urgent}, nil
}

// download fetches and verifies a pack, and remembers it until it is installed.
func (s *Service) download(ctx context.Context, version, address string) (*rulepack.Pack, error) {
	s.mu.Lock()
	p := s.offered
	s.mu.Unlock()
	if p == nil || p.Manifest.Version != version {
		archive, err := s.Feed.Document(ctx, address)
		if err != nil {
			return nil, err
		}
		if p, err = rulepack.Read(archive); err != nil {
			return nil, err
		}
		if p.Manifest.Version != version {
			return nil, fmt.Errorf("the file contains rules %s", p.Manifest.Version)
		}
	}
	if err := p.Verify(s.Keys, s.Running, time.Now()); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offered = p
	return p, nil
}

// Fetch starts a trial of the version that Check has offered.
func (s *Service) Fetch(ctx context.Context, version string) error {
	offer, err := s.Check(ctx)
	if err != nil {
		return err
	}
	if version == "" || offer.Version != version {
		return invalid("rules %s are not on offer; check for new rules again", version)
	}
	s.mu.Lock()
	p := s.offered
	s.mu.Unlock()
	_, err = s.add(ctx, p, store.RulesFromFeed)
	return err
}
