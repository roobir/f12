package store

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/attack"
)

// EachLearned passes on what the filter of a site only reported, newest first, without holding all of it
// in memory.
func (s *Store) EachLearned(ctx context.Context, site string, visit func(attack.Event)) error {
	rows, err := s.events.QueryContext(ctx, `SELECT event FROM attacks WHERE site = ? AND NOT blocked ORDER BY id DESC`, site)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var e attack.Event
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &e); err != nil {
			return err
		}
		visit(e)
	}
	return rows.Err()
}

// RuleCount says how many requests one rule found.
type RuleCount struct {
	ID       int    `json:"id"`
	Message  string `json:"message"`
	Requests int    `json:"requests"`
}

// maxCounted limits the work for a site under attack; the newest events say enough.
const maxCounted = 5000

// TopRules lists the rules that found the most on a site since a moment, blocked or not.
func (s *Store) TopRules(ctx context.Context, site string, since time.Time, limit int) ([]RuleCount, error) {
	rows, err := s.events.QueryContext(ctx, `SELECT id, node, event FROM attacks WHERE site = ? AND at >= ? ORDER BY id DESC LIMIT ?`, site, since.UnixMilli(), maxCounted)
	if err != nil {
		return nil, err
	}
	events, err := scanAttacks(rows)
	if err != nil {
		return nil, err
	}
	counts := map[int]*RuleCount{}
	for _, e := range events {
		seen := map[int]bool{}
		for _, r := range e.Rules {
			if seen[r.ID] || !model.Excludable(r.ID) { // the others only add up the score
				continue
			}
			seen[r.ID] = true
			if counts[r.ID] == nil {
				counts[r.ID] = &RuleCount{ID: r.ID, Message: r.Message}
			}
			counts[r.ID].Requests++
		}
	}
	out := make([]RuleCount, 0, len(counts))
	for _, c := range counts {
		out = append(out, *c)
	}
	slices.SortFunc(out, func(a, b RuleCount) int { return cmp.Or(b.Requests-a.Requests, a.ID-b.ID) })
	return out[:min(len(out), limit)], nil
}
