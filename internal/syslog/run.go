package syslog

// Sending, round after round.

import (
	"context"
	"errors"
	"log/slog"
	"syscall"
	"time"
)

const (
	round     = time.Second
	batch     = 5000 // messages of one kind in a round
	firstWait = 2 * time.Second
	lastWait  = 30 * time.Second
	// steady is how long UDP has to go without an error before it counts as working again: it only fails
	// after a message, so every second one seems to arrive.
	steady = time.Minute
)

// Run sends until ctx ends.
func (s *Service) Run(ctx context.Context) {
	defer s.hangUp()
	defer func() { s.follow.save(context.WithoutCancel(ctx)) }()
	pause := firstWait
	for wait := round; ; {
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
			s.hangUp()
			s.failed, pause = time.Time{}, firstWait
		case <-time.After(wait):
		}
		wait = round
		settings, _ := s.Current()
		err := s.round(ctx, settings)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			s.broke()
			wait, pause = pause, min(2*pause, lastWait)
		} else {
			pause = firstWait
		}
		s.note(settings, err)
	}
}

// note keeps the status after a round.
func (s *Service) note(settings Settings, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.settings != settings {
		return // it was about the old ones
	}
	switch {
	case err != nil:
		if s.failed = time.Now(); s.status.Since == 0 {
			s.status.Since = s.failed.Unix()
			slog.Warn("syslog messages cannot be sent; trying again", "err", err)
		}
		s.status.Problem = err.Error()
	case s.status.Since > 0 && (!settings.Enabled || s.out != nil) && (settings.Protocol != UDP || time.Since(s.failed) > steady):
		s.status.Problem, s.status.Since = "", 0
		slog.Info("syslog messages are sent again")
	}
}

func (s *Service) round(ctx context.Context, settings Settings) error {
	if !settings.Enabled {
		s.drain()
		return s.follow.skip(ctx)
	}
	if s.out != nil && s.out.problem() != nil {
		s.broke() // a server may close a connection that has been quiet; only failing to open one is a problem
		if settings.Protocol == UDP {
			return errNobody
		}
	}
	if s.out == nil {
		out, err := dial(ctx, settings)
		if err != nil {
			return err
		}
		s.out = out
	}
	dropped, err := s.follow.next(ctx, settings, s.siteName, s.send)
	s.count(0, dropped)
	if err != nil {
		return err
	}
	return s.requests(settings)
}

var errNobody = errors.New("no program listens on this UDP port")

func (s *Service) send(m message) error {
	err := s.out.send(m.format(s.out.Format, s.host))
	if errors.Is(err, syscall.EMSGSIZE) { // too long for UDP, and would be the next time
		s.count(0, 1)
		return nil
	} else if err != nil {
		return err
	}
	s.count(1, 0)
	return nil
}

func (s *Service) count(sent, dropped int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.Sent, s.status.Dropped = s.status.Sent+sent, s.status.Dropped+dropped
	if sent > 0 {
		s.status.LastAt = time.Now().Unix()
	}
}

// broke is hangUp for a connection that failed.
func (s *Service) broke() {
	if s.out != nil && s.out.Protocol != UDP {
		s.follow.rewind()
	}
	s.hangUp()
}

func (s *Service) hangUp() {
	if s.out != nil {
		s.out.close()
		s.out = nil
	}
}
