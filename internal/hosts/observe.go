package hosts

// Judging how the first hosts do with new settings.

import (
	"context"
	"fmt"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/xds"
)

// silentAfter is how old the last report of a host may be when its trial ends.
const silentAfter = 6 * time.Second

// observe waits until the first hosts have proven themselves, or one has not.
func (s *Service) observe(ctx context.Context, t Trial) error {
	end, accepted := time.Now().Add(t.Accept), false
	for {
		s.mu.Lock()
		reported := s.reported
		waiting, err := s.problem(t.Site)
		if err == nil && waiting == "" && !accepted {
			accepted, end = true, time.Now().Add(t.Watch)
		}
		over := !time.Now().Before(end)
		if err == nil && over {
			if waiting == "" {
				waiting = s.silent()
			}
			if waiting != "" {
				err = fmt.Errorf("%w: %s got them first and has not confirmed them", ErrHeldBack, waiting)
			}
		}
		s.mu.Unlock()
		if err != nil || over {
			return err
		}
		select {
		case <-reported:
		case <-time.After(time.Until(end)):
		case <-ctx.Done():
			return ctx.Err()
		case <-s.done:
			return fmt.Errorf("%w: this control host is stopping", ErrHeldBack)
		}
	}
}

// problem looks at the latest reports. waiting names a host that has not answered yet. The caller
// holds s.mu.
func (s *Service) problem(site func(string) string) (waiting string, err error) {
	for id, o := range s.trial.first {
		st := s.state[id]
		if st == nil {
			return "", fmt.Errorf("%w: the host that got them first was removed", ErrHeldBack)
		}
		switch v, problem := o.verdict(st.report); {
		case v == Rejected:
			return "", fmt.Errorf("%w: %s: %s", xds.ErrRejected, st.host.Name, problem)
		case !st.report.EngineUp:
			return "", fmt.Errorf("%w: the proxy on %s stopped working with them", ErrHeldBack, st.host.Name)
		case v == Behind || !st.online():
			waiting = st.host.Name
		}
		for siteID, x := range s.trial.seen[st.host.Group] {
			if x.worse() {
				return "", fmt.Errorf("%w: on %s, %.0f%% of the answers of %s were server errors, compared with %.0f%% on the other hosts",
					ErrHeldBack, st.host.Name, 100*x.first.rate(), site(siteID), 100*x.others.rate())
			}
		}
	}
	return waiting, nil
}

// silent names a first host that no longer reports. The caller holds s.mu.
func (s *Service) silent() string {
	for id := range s.trial.first {
		if st := s.state[id]; time.Since(st.at) > silentAfter {
			return st.host.Name
		}
	}
	return ""
}

// count adds a report to the comparison. The caller holds s.mu.
func (s *Service) count(h *store.Host, r *link.Report) {
	if s.trial == nil || r.Sample == nil || s.trial.seen[h.Group] == nil {
		return
	}
	o, first := s.trial.first[h.ID]
	if first && r.Config != o.version {
		return // still the figures of the old settings
	}
	for id, now := range r.Sample.Sites {
		x := s.trial.seen[h.Group][id]
		if x == nil {
			x = &share{}
			s.trial.seen[h.Group][id] = x
		}
		if first {
			x.first.add(now)
		} else {
			x.others.add(now)
		}
	}
}

// compared reports whether the figures of a host are needed for a trial. The caller holds s.mu.
func (s *Service) compared(h *store.Host) bool { return s.trial != nil && s.trial.seen[h.Group] != nil }
