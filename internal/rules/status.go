package rules

// What administrators see.

import (
	"context"

	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/store"
)

// Status is the state of the firewall rules.
type Status struct {
	Active Pack     `json:"active"`
	Staged *OnTrial `json:"staged,omitempty"`
	Kept   []Pack   `json:"kept"` // can be used again
	// Problem says why the last automatic change failed.
	Problem string `json:"problem,omitempty"`
}

// Pack describes a pack compared to the one in use.
type Pack struct {
	Version   string `json:"version"`
	Source    string `json:"source"`
	Changelog string `json:"changelog,omitempty"`
	Urgent    bool   `json:"urgent,omitempty"`
	Added     int    `json:"added"`
	Removed   int    `json:"removed"`
	Gone      []Gone `json:"gone"`
}

// Gone is an exception for a rule that a pack no longer has.
type Gone struct {
	Site   string `json:"site"` // its name
	RuleID int    `json:"ruleId"`
}

// OnTrial is the pack on trial.
type OnTrial struct {
	Pack
	EnforceAt int64 `json:"enforceAt"`
	Accepted  []int `json:"accepted"`
	Findings  int   `json:"findings"` // requests that only this pack would have blocked
}

// Status describes all packs. It is empty where F12 runs without the firewall module.
func (s *Service) Status(ctx context.Context) (*Status, error) {
	st, err := s.state(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.Store.Rulepacks(ctx)
	if err != nil {
		return nil, err
	}
	out := &Status{Kept: []Pack{}, Problem: s.lastProblem()}
	for _, stored := range list {
		p, err := s.describe(ctx, st.Active, stored)
		if err != nil {
			return nil, err
		}
		switch p.Version {
		case st.Active:
			out.Active = p
		case st.Staged:
			out.Staged = &OnTrial{Pack: p, EnforceAt: st.EnforceAt, Accepted: st.Accepted}
			if out.Staged.Findings, err = s.Store.CountTrial(ctx, p.Version); err != nil {
				return nil, err
			}
		default:
			out.Kept = append(out.Kept, p)
		}
	}
	return out, nil
}

// OnTrial returns the version on trial, or nothing.
func (s *Service) OnTrial(ctx context.Context) (string, error) {
	st, err := s.state(ctx)
	if err != nil {
		return "", err
	}
	return st.Staged, nil
}

func (s *Service) describe(ctx context.Context, active string, stored store.Rulepack) (Pack, error) {
	d, err := s.details(ctx, stored.Version)
	if err != nil {
		return Pack{}, err
	}
	now, err := s.details(ctx, active)
	if err != nil {
		return Pack{}, err
	}
	out := Pack{Version: stored.Version, Source: stored.Source, Changelog: d.changelog, Urgent: d.urgent, Added: extra(d.ids, now.ids), Removed: extra(now.ids, d.ids)}
	out.Gone, err = s.gone(ctx, active, stored.Version)
	return out, err
}

// extra counts what a has and b does not.
func extra(a, b map[int]bool) (n int) {
	for id := range a {
		if !b[id] {
			n++
		}
	}
	return n
}

// Patches returns the list in use.
func (s *Service) Patches() *patch.Catalogue {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.patches
}

func (s *Service) setPatches(c *patch.Catalogue) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.patches = c
}
