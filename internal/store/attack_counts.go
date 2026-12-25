package store

import (
	"context"
	"time"
)

// AttackCount sums up the events of a site.
type AttackCount struct {
	Site    string `json:"site"`
	Blocked int64  `json:"blocked"`
	Learned int64  `json:"learned"` // would have been blocked
	Dropped int64  `json:"dropped"`
}

// AttackCounts sums up events since a moment, by site.
func (s *Store) AttackCounts(ctx context.Context, since time.Time) ([]AttackCount, error) {
	rows, err := s.events.QueryContext(ctx, `SELECT site, COUNT(CASE WHEN blocked THEN 1 END), COUNT(CASE WHEN NOT blocked THEN 1 END), CAST(SUM(dropped) AS BIGINT) FROM attacks WHERE at >= ? GROUP BY site ORDER BY site`, since.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AttackCount{}
	for rows.Next() {
		var c AttackCount
		if err := rows.Scan(&c.Site, &c.Blocked, &c.Learned, &c.Dropped); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
