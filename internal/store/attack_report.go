package store

import (
	"context"
	"encoding/json"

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
