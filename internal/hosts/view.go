package hosts

// What the administrator sees of the other hosts.

import (
	"context"
	"net/http"
	"time"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/store"
)

// States of a host's settings.
const (
	Current  = "current"
	Behind   = "behind"   // has not confirmed the newest settings yet
	Rejected = "rejected" // its proxy refused them and still runs the previous ones
)

// View is a host as the administrator sees it.
type View struct {
	store.Host
	Local    bool   `json:"local"` // the control host itself
	Online   bool   `json:"online"`
	EngineUp bool   `json:"engineUp"`
	Address  string `json:"address"`
	State    string `json:"state"`
	Problem  string `json:"problem,omitempty"`
	// Standby is what the administrator chose, and Away what the host does about it.
	Standby bool         `json:"standby"`
	Away    bool         `json:"away"`
	Shared  *link.Shared `json:"shared,omitempty"`
	Link    *Link        `json:"link,omitempty"` // only of another host that is online
	// Started is when F12 started there; ActiveSince is when the host took over its shared address. Zero: not known.
	Started     int64 `json:"started,omitempty"`
	ActiveSince int64 `json:"activeSince,omitempty"`
	// Update says how the host gets the version of this control host; empty when it has it.
	Update        string `json:"update,omitempty"`
	UpdateProblem string `json:"updateProblem,omitempty"`
	// Base is the state of the system below F12. The page that shows it asks on its own: it can be long.
	Base *base.Status `json:"-"`
}

// Link is the connection of a host to this control host.
type Link struct {
	Since  int64   `json:"since"`
	Silent int     `json:"silent"` // seconds since the last report
	Millis float64 `json:"millis"` // to answer a report; zero if the host has not measured it
	Missed int     `json:"missed"` // reports without an answer in the last minutes
}

// touch notes that a host is there. The caller holds s.mu.
func (s *Service) touch(h *store.Host, r *http.Request) *state {
	st := s.state[h.ID]
	if st == nil {
		st = &state{}
		s.state[h.ID] = st
	}
	if !st.online() {
		st.since = time.Now()
	}
	st.host, st.contact, st.address = *h, time.Now(), clientIP(r)
	return st
}

// List describes all hosts except the control host itself.
func (s *Service) List(ctx context.Context) ([]View, error) {
	rows, err := s.store.Hosts(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]View, 0, len(rows))
	for _, h := range rows {
		v := View{Host: h, State: Behind, Standby: s.standby[h.ID]}
		if st := s.state[h.ID]; st != nil {
			v.Online, v.Address = st.online(), st.address
			if r := st.report; r != nil {
				v.Started, v.Base = r.Started, r.Base
				v.Version, v.Engine, v.EngineUp, v.LastSeen = r.Version, r.Engine, v.Online && r.EngineUp, st.at.Unix()
				if v.Online {
					v.Away, v.Shared = r.Standby, r.Shared
				}
				v.State, v.Problem = s.current(h).verdict(r)
				if v.Online && !st.at.Before(st.since) { // else the report is from before it was away
					v.Link = &Link{Since: st.since.Unix(), Silent: int(time.Since(st.at).Seconds()), Millis: r.Millis, Missed: r.Missed}
				}
			}
		}
		s.updateOf(&v)
		out = append(out, v)
	}
	return out, nil
}

// verdict compares a report with what the host should run.
func (o offer) verdict(r *link.Report) (state, problem string) {
	switch {
	case r.Config != o.version || r.Waiting:
		return Behind, ""
	case r.Problem != "":
		return Rejected, r.Problem
	}
	return Current, ""
}

// Samples returns the latest live figures of every connected host, and whether some that carry traffic have sent none.
func (s *Service) Samples() (samples []live.Sample, missing bool) {
	fresh := 12 * time.Second // while nobody looks, hosts report every 5 seconds
	if s.Watched() {
		fresh = 5 * time.Second
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []live.Sample{}
	for _, st := range s.state {
		if !st.online() || st.report == nil {
			continue
		}
		if st.report.Sample == nil || time.Since(st.at) >= fresh {
			missing = missing || st.report.EngineUp
			continue
		}
		sample := *st.report.Sample
		sample.Host = st.host.Name
		out = append(out, sample)
	}
	return out, missing
}

// EngineUp reports whether any other host carries traffic.
func (s *Service) EngineUp() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.state {
		if st.online() && st.report != nil && st.report.EngineUp {
			return true
		}
	}
	return false
}
