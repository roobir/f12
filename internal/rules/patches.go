package rules

// The list of virtual patches: the one in this version of F12, or a newer one that came from outside. It changes like
// the firewall rules do: every host tries it, and the old one stays if one of them objects.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/store"
)

// PatchTag comes before the version in the names of published lists.
const PatchTag = "patches-"

const storedPatches = "patches/list" // sealed like a secret, although it is none: that needs no other table

// PatchFile is the name of a published list.
func PatchFile(version string) string { return "f12-patches-" + version + ".json" }

// PatchOffer is the newest list in the feed. Version is empty if there is nothing newer.
type PatchOffer struct {
	Version   string `json:"version,omitempty"`
	Changelog string `json:"changelog,omitempty"`
	Added     int    `json:"added"`
}

// openPatches reads the stored list. One that this F12 cannot use is no reason not to start.
func (s *Service) openPatches(ctx context.Context) {
	s.patches = patch.BuiltIn()
	raw, err := s.Store.Secret(ctx, storedPatches)
	if errors.Is(err, store.ErrNotFound) {
		return
	}
	if err == nil {
		var c *patch.Catalogue
		if c, _, err = patch.Open(raw, s.Keys); err == nil {
			if c.Newer(s.patches) {
				s.patches = c
			}
			return
		}
	}
	slog.Warn("the stored virtual patches cannot be used, so those of this version are", "err", err)
}

// CheckPatches looks for a newer list.
func (s *Service) CheckPatches(ctx context.Context) (*PatchOffer, error) {
	_, offer, err := s.findPatches(ctx)
	return offer, err
}

// FetchPatches installs the list that CheckPatches has offered.
func (s *Service) FetchPatches(ctx context.Context, version string) error {
	raw, offer, err := s.findPatches(ctx)
	if err != nil {
		return err
	}
	if version == "" || offer.Version != version {
		return invalid("virtual patches %s are not on offer; check for new ones again", version)
	}
	_, err = s.AddPatches(ctx, raw)
	return err
}

func (s *Service) findPatches(ctx context.Context) (raw []byte, offer *PatchOffer, err error) {
	releases, err := s.Feed.Releases(ctx, feed.Asked)
	if err != nil {
		return nil, nil, fmt.Errorf("look for new virtual patches: %w", err)
	}
	now := s.Patches()
	best, address := now.Version, ""
	for _, r := range releases {
		if version, ok := strings.CutPrefix(r.Tag, PatchTag); ok && newer(version, best) {
			best, address = version, r.Assets[PatchFile(version)]
		}
	}
	if best == now.Version {
		return nil, &PatchOffer{}, nil
	}
	if raw, err = s.Feed.Document(ctx, address); err != nil {
		return nil, nil, fmt.Errorf("virtual patches %s: %w", best, err)
	}
	c, o, err := s.readPatches(raw)
	if err != nil {
		return nil, nil, err
	}
	if c.Version != best {
		return nil, nil, fmt.Errorf("the file contains virtual patches %s, not %s", c.Version, best)
	}
	offer = &PatchOffer{Version: best, Changelog: o.Changelog}
	for _, p := range c.Patches {
		if now.Find(p.ID) == nil {
			offer.Added++
		}
	}
	return raw, offer, nil
}

func (s *Service) readPatches(raw []byte) (*patch.Catalogue, *patch.Offer, error) {
	c, o, err := patch.Open(raw, s.Keys)
	if err != nil {
		return nil, nil, err
	}
	return c, o, o.Usable(s.Running, time.Now())
}

// AddPatches installs a list from outside on all hosts.
func (s *Service) AddPatches(ctx context.Context, raw []byte) (version string, err error) {
	c, _, err := s.readPatches(raw)
	if err != nil {
		return "", invalid("%w", err)
	}
	s.changing.Lock()
	defer s.changing.Unlock()
	st, err := s.state(ctx)
	if err != nil {
		return c.Version, err
	}
	before := s.Patches()
	if !c.Newer(before) {
		return c.Version, invalid("virtual patches %s are not newer than those in use (%s)", c.Version, before.Version)
	}
	in, err := s.installation(ctx, *st)
	if err != nil {
		return c.Version, err
	}
	in.Patches = c
	if err := s.Control.UseRules(ctx, in, func(ctx context.Context) error { return s.Store.SetSecret(ctx, storedPatches, raw) }); err != nil {
		return c.Version, err
	}
	s.setPatches(c)
	slog.Info("the virtual patches changed", "version", c.Version, "patches", len(c.Patches))
	return c.Version, nil
}
