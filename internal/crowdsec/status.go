package crowdsec

// How the connection is doing.

import (
	"log/slog"
	"time"

	"github.com/roobir/f12/internal/blocklist"
)

// alertAfter leaves out short breaks, such as an update of CrowdSec.
const alertAfter = time.Minute

// emptyAfter: the public lists of CrowdSec arrive within hours of the start.
const emptyAfter = 24 * time.Hour

// Status is what the administrator sees.
type Status struct {
	On        bool   `json:"on"`
	Connected bool   `json:"connected"`
	Addresses int    `json:"addresses"` // blocked addresses and ranges
	LastNews  int64  `json:"lastNews"`  // when the server last answered; 0 = never
	Problem   string `json:"problem,omitempty"`
	// Full says that the server has more blocks than F12 takes, so some are missing.
	Full bool `json:"full,omitempty"`
	// Wide is how many ranges are left out because they would shut out too much of the internet.
	Wide int `json:"wide,omitempty"`
	// Alert says that the problem has lasted for a while.
	Alert bool `json:"alert"`
	// Empty says that the server answers, but has had no address to block for a day.
	Empty bool `json:"empty"`
}

// Status describes the connection.
func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.status
	out.Alert = out.Problem != "" && time.Since(s.failed) > alertAfter
	out.Empty = !s.empty.IsZero() && time.Since(s.empty) > emptyAfter
	return out
}

func (s *Service) set(change func(*Status)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(&s.status)
}

func (s *Service) note(err error) {
	addresses := len(s.sorted.Ranges(time.Now()))
	s.set(func(st *Status) {
		if err != nil && st.Problem == "" {
			s.failed = time.Now()
			slog.Warn("no news from CrowdSec; sites stay open and known blocks stay until they end", "err", err)
		} else if err == nil && !st.Connected {
			slog.Info("connected to CrowdSec", "blocked", addresses)
		}
		if err != nil || addresses > 0 {
			s.empty = time.Time{}
		} else if s.empty.IsZero() {
			s.empty = time.Now()
		}
		st.On, st.Connected, st.Problem, st.Addresses, st.Full, st.Wide = true, err == nil, "", addresses, s.full, s.wide
		if err != nil {
			st.Problem = err.Error()
		} else {
			st.LastNews = time.Now().Unix()
		}
	})
}

// turnOff forgets everything, once.
func (s *Service) turnOff() {
	if s.off {
		return
	}
	s.off, s.full, s.wide, s.current, s.sorted = true, false, 0, nil, nil
	clear(s.entries)
	s.remember(nil)
	s.publish(blocklist.List{})
	s.set(func(st *Status) { *st, s.empty = Status{}, time.Time{} })
}
