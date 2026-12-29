package store

import (
	"context"
	"time"

	"github.com/roobir/f12/internal/patch"
)

// PatchCount says how many requests one virtual patch found.
type PatchCount struct {
	Requests int   `json:"requests"`
	Blocked  int   `json:"blocked"`
	Last     int64 `json:"last"` // Unix milliseconds
}

// PatchCounts counts the newest events since a moment, by the ID of the patch. Most events have nothing to do with a
// patch; the database leaves those out.
func (s *Store) PatchCounts(ctx context.Context, c *patch.Catalogue, since time.Time) (map[string]*PatchCount, error) {
	rows, err := s.events.QueryContext(ctx, `SELECT id, node, event FROM attacks WHERE at >= ? AND event LIKE '%"id":5_____,%' ORDER BY id DESC LIMIT ?`,
		since.UnixMilli(), maxCounted)
	if err != nil {
		return nil, err
	}
	events, err := scanAttacks(rows)
	if err != nil {
		return nil, err
	}
	out := map[string]*PatchCount{}
	for _, e := range events {
		seen := map[string]bool{}
		for _, r := range e.Rules {
			p := c.ByRule(r.ID)
			if p == nil || seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			if out[p.ID] == nil {
				out[p.ID] = &PatchCount{Last: e.At}
			}
			out[p.ID].Requests++
			if e.Blocked {
				out[p.ID].Blocked++
			}
		}
	}
	return out, nil
}
