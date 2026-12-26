package watch

import (
	"context"
	"slices"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/store"
)

// Current lists the problems that go on. The log waits a little before it calls a problem over, but a
// host that is back is known at once, and the page of the hosts already says so.
func (s *Service) Current(ctx context.Context) []store.Incident {
	open := s.tracker.current()
	if !slices.ContainsFunc(open, aboutHost) {
		return open
	}
	list, err := s.Hosts.List(ctx)
	if err != nil {
		return open // nothing newer is known
	}
	return without(open, list)
}

func aboutHost(i store.Incident) bool { return i.Code == HostLost || i.Code == HostFailed }

// without leaves out what the hosts themselves no longer show.
func without(open []store.Incident, list []hosts.View) []store.Incident {
	now := map[key]bool{}
	view{hosts: list}.fleet(func(c Condition) { now[c.key()] = true })
	return slices.DeleteFunc(open, func(i store.Incident) bool { return aboutHost(i) && !now[key{i.Code, i.Object}] })
}
