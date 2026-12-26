package store

// News in the event log: something happened that is no problem.

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"
)

// Info is the severity of news.
const Info = "info"

// AddNews writes to the event log and to the log of F12. It only logs a failure: what it tells about has
// happened anyway.
func (s *Store) AddNews(ctx context.Context, i Incident) {
	slog.Info("news", "event", i.Code, "object", i.Name, "message", i.Message)
	i.Severity, i.Started = Info, time.Now().Unix()
	i.Ended = i.Started
	if _, err := s.StartIncident(context.WithoutCancel(ctx), i); err != nil {
		slog.Error("could not write the event log", "event", i.Code, "err", err)
	}
}

// LastNews returns the newest entry with one of the codes, or ErrNotFound.
func (s *Store) LastNews(ctx context.Context, codes ...string) (*Incident, error) {
	var last *Incident
	for _, code := range codes {
		found, err := s.incidents(ctx, `WHERE code = ? ORDER BY id DESC LIMIT 1`, code)
		if err != nil {
			return nil, err
		}
		if len(found) > 0 && (last == nil || found[0].ID > last.ID) {
			last = &found[0]
		}
	}
	if last == nil {
		return nil, ErrNotFound
	}
	return last, nil
}

// groups are what people filter by. Each has some kinds of objects.
var groups = map[string][]string{
	"sites":        {"sites", "pools", "scripts"},
	"hosts":        {"hosts"},
	"certificates": {"certificates"},
	"protection":   {"attacks", "crowdsec", "rules", "filter"},
	"settings":     {"settings"},
	"system":       {"system"},
}

// ErrNoGroup means that a filter names a group that does not exist.
var ErrNoGroup = errors.New("there is no such group of events")

// IncidentFilter chooses entries. Empty fields choose all.
type IncidentFilter struct {
	Before int64 // an ID
	News   *bool // true: only news; false: only problems
	Group  string
	Limit  int
}

// FindIncidents lists entries, newest first.
func (s *Store) FindIncidents(ctx context.Context, f IncidentFilter) ([]Incident, error) {
	where, args := `WHERE (? = 0 OR id < ?)`, []any{f.Before, f.Before}
	if f.News != nil {
		where += ` AND (severity = 'info') = ?`
		args = append(args, *f.News)
	}
	if f.Group != "" {
		kinds, ok := groups[f.Group]
		if !ok {
			return nil, ErrNoGroup
		}
		where += ` AND kind IN (?, ?, ?, ?)`
		for i := range 4 {
			args = append(args, kinds[min(i, len(kinds)-1)])
		}
	}
	return s.incidents(ctx, where+` ORDER BY id DESC LIMIT ?`, append(args, f.Limit)...)
}

// GroupOf returns the group of a kind of object, or "".
func GroupOf(kind string) string {
	for name, kinds := range groups {
		if slices.Contains(kinds, kind) {
			return name
		}
	}
	return ""
}
