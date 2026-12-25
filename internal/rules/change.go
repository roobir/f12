package rules

// The life of a pack: trial, use, and back.

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/store"
)

// Trial is how long new rules only report before they protect.
const Trial = 7 * 24 * time.Hour

// Stage starts a trial of rules that are already here.
func (s *Service) Stage(ctx context.Context, version string) error {
	s.changing.Lock()
	defer s.changing.Unlock()
	st, err := s.state(ctx)
	if err != nil {
		return err
	}
	return s.stage(ctx, st, version)
}

func (s *Service) stage(ctx context.Context, st *store.RuleState, version string) error {
	if version == st.Active || version == st.Staged {
		return invalid("rules %s are in use already", version)
	}
	return s.change(ctx, store.RuleState{Active: st.Active, Staged: version, EnforceAt: time.Now().Add(Trial).Unix()})
}

// Accept notes that exceptions for the rules in gone stop working with the rules on trial.
func (s *Service) Accept(ctx context.Context, gone []int) error {
	s.changing.Lock()
	defer s.changing.Unlock()
	st, err := s.state(ctx)
	if err != nil {
		return err
	}
	if st.Staged == "" {
		return invalid("no rules are on trial")
	}
	st.Accepted = gone
	s.setProblem("")
	return s.Store.SetRuleState(ctx, *st)
}

// Enforce lets a pack protect all sites from now on. gone lists the rules that have exceptions and
// are missing in the pack, as far as the administrator knows.
func (s *Service) Enforce(ctx context.Context, version string, gone []int) error {
	s.changing.Lock()
	defer s.changing.Unlock()
	st, err := s.state(ctx)
	if err != nil {
		return err
	}
	if version == st.Active {
		return invalid("rules %s are in use already", version)
	}
	if version == st.Staged {
		gone = slices.Concat(gone, st.Accepted)
	}
	missing, err := s.gone(ctx, st.Active, version)
	if err != nil {
		return err
	}
	for _, g := range missing {
		if !slices.Contains(gone, g.RuleID) {
			return invalid("an exception of %s is for rule %d, which rules %s no longer have", g.Site, g.RuleID, version)
		}
	}
	next := store.RuleState{Active: version}
	if st.Staged != version {
		next.Staged, next.EnforceAt, next.Accepted = st.Staged, st.EnforceAt, st.Accepted
	}
	return s.change(ctx, next)
}

// Discard ends the trial. The pack stays, in case somebody wants it later.
func (s *Service) Discard(ctx context.Context) error {
	s.changing.Lock()
	defer s.changing.Unlock()
	st, err := s.state(ctx)
	if err != nil {
		return err
	}
	if st.Staged == "" {
		return invalid("no rules are on trial")
	}
	return s.change(ctx, store.RuleState{Active: st.Active})
}

// change switches all hosts and records it only when none of them objects.
func (s *Service) change(ctx context.Context, next store.RuleState) error {
	in, err := s.installation(ctx, next)
	if err != nil {
		return err
	}
	if err := s.Control.UseRules(ctx, in, func(ctx context.Context) error { return s.Store.SetRuleState(ctx, next) }); err != nil {
		return err
	}
	s.setProblem("")
	slog.Info("the firewall rules changed", "protecting", next.Active, "on trial", next.Staged)
	// Leftovers do no harm, so problems here are not the caller's.
	if err := errors.Join(s.Store.ForgetTrials(ctx, next.Staged), rulepack.Prune(s.Dir, next.Active, next.Staged)); err != nil {
		slog.Warn("old firewall rules cannot be removed", "err", err)
	}
	return nil
}

func (s *Service) state(ctx context.Context) (*store.RuleState, error) {
	if s.Image == "" {
		return nil, invalid("this F12 runs without the firewall module")
	}
	return s.Store.RuleState(ctx)
}
