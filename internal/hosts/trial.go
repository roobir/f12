package hosts

// New settings go to one host of each group first. The others only get them once that one has
// accepted them and carried traffic with them for a while.

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/store"
)

// ErrHeldBack means that the first host did badly, and that no other host got the settings.
var ErrHeldBack = errors.New("the new settings were taken back before they reached the other hosts")

// Trial describes settings to try.
type Trial struct {
	ByGroup map[string][]byte
	Accept  time.Duration // how long a host may take to load them
	Watch   time.Duration // how long to compare it with the others after that
	Site    func(id string) string
}

type trial struct {
	first map[string]offer             // by host ID
	seen  map[string]map[string]*share // by group and site
}

// current is what a host should run. The caller holds s.mu.
func (s *Service) current(h store.Host) offer {
	if s.trial != nil {
		if o, ok := s.trial.first[h.ID]; ok {
			return o
		}
	}
	return s.offers[h.Group]
}

// Try returns nil if the settings may go to everyone, which Offer then does. After an error, all
// hosts run what they ran before.
func (s *Service) Try(ctx context.Context, t Trial) error {
	s.mu.Lock()
	s.trial = s.choose(t.ByGroup)
	if s.trial == nil {
		s.mu.Unlock()
		return nil
	}
	s.offered.wake()
	s.mu.Unlock()
	err := s.observe(ctx, t)
	if err != nil {
		s.mu.Lock()
		s.distrust()
		s.trial = nil
		s.offered.wake()
		s.mu.Unlock()
	}
	return err
}

// choose picks the first host of every group that has several and would get something new. It
// returns nil if there is nobody to protect. The caller holds s.mu.
func (s *Service) choose(byGroup map[string][]byte) *trial {
	fit := map[string][]store.Host{}
	for _, st := range s.state {
		if !st.online() || !st.sound || st.report == nil || !st.report.EngineUp {
			continue
		}
		if v, _ := s.offers[st.host.Group].verdict(st.report); v == Current {
			fit[st.host.Group] = append(fit[st.host.Group], st.host)
		}
	}
	t := &trial{first: map[string]offer{}, seen: map[string]map[string]*share{}}
	for group, list := range fit {
		o := newOffer(byGroup[group])
		if len(list) < 2 || o.version == s.offers[group].version {
			continue
		}
		h := slices.MinFunc(list, func(a, b store.Host) int { return strings.Compare(a.Name+"/"+a.ID, b.Name+"/"+b.ID) })
		t.first[h.ID], t.seen[group] = o, map[string]*share{}
	}
	if len(t.first) == 0 {
		return nil
	}
	return t
}
