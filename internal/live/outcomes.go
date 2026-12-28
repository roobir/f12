package live

// Whether anything behind F12 answers, judged by what happened to the last requests. That works without a
// health check too, but only while somebody visits.

import "time"

const (
	enoughFailures = 3 // in a row; one alone may be a single slow page
	forgetAfter    = 10 * time.Minute
)

// outcome is how the last requests to a site went.
type outcome struct {
	total, gateway int64 // as last counted
	failures       int64 // since the last request that got an answer
	at             time.Time
}

type outcomes map[string]outcome

// update compares counters, which works over any time that nobody was watching.
func (o outcomes) update(r reading) {
	for id := range o {
		if _, there := r.sites[id]; !there {
			delete(o, id)
		}
	}
	for id, now := range r.sites {
		was, known := o[id]
		if now.total < was.total { // Envoy was restarted
			was = outcome{}
		}
		if known && now.total == was.total {
			continue
		}
		requests, failures := now.total-was.total, now.gateway-was.gateway
		next := outcome{total: now.total, gateway: now.gateway, at: r.at}
		// What happened before the first look is too old to judge.
		if known && failures >= requests {
			next.failures = was.failures + failures
		}
		o[id] = next
	}
}

// failing returns when the last request failed, if the site only gives errors.
func (o outcomes) failing(id string, now time.Time) (at int64, failing bool) {
	if o[id].failures < enoughFailures || now.Sub(o[id].at) >= forgetAfter {
		return 0, false
	}
	return o[id].at.UnixMilli(), true
}

// MarkUnchecked corrects what Envoy says about members of pools without a health check: it calls them healthy.
func (s Sample) MarkUnchecked(checked func(pool string) bool) {
	for id, members := range s.Pools {
		if checked(id) {
			continue
		}
		for i := range members {
			if members[i].State == Healthy {
				members[i].State = Unchecked
			}
		}
	}
}
