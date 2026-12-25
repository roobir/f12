package rules

// What happens without anyone asking.

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

const (
	checkEvery = time.Minute
	retryAfter = time.Hour // when the switch at the end of a trial failed
)

// Run starts the trial of rules from a new image, and ends trials in time.
func (s *Service) Run(ctx context.Context) {
	if s.Image == "" {
		return
	}
	if s.fresh != "" {
		err := s.Stage(ctx, s.fresh)
		if err == nil {
			err = s.Store.Audit(ctx, "f12", "", "started trial of firewall rules from the image", s.fresh)
		}
		if err != nil {
			s.report("the rules of the new container image cannot be tried", err)
		}
	}
	for wait := checkEvery; ; {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = checkEvery
		if err := s.finish(ctx, time.Now()); err != nil && ctx.Err() == nil {
			s.report("the trial is over, but the new rules cannot be used", err)
			wait = retryAfter
		}
	}
}

// finish ends a trial whose time is over. Exceptions that would stop working hold it up.
func (s *Service) finish(ctx context.Context, now time.Time) error {
	st, err := s.state(ctx)
	if err != nil || st.Staged == "" || now.Unix() < st.EnforceAt {
		return err
	}
	if err := s.Enforce(ctx, st.Staged, nil); err != nil {
		return err
	}
	return s.Store.Audit(ctx, "f12", "", "ended the trial of firewall rules", st.Staged)
}

func (s *Service) report(what string, err error) {
	slog.Error(what, "err", err)
	s.setProblem(what + ": " + strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": "))
}

func (s *Service) setProblem(text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.problem = text
}

func (s *Service) lastProblem() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.problem
}
