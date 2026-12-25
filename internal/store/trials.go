package store

// What rules on trial found. Only events that the rules in use did not report as well are of
// interest: these requests would be blocked for the first time.

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/roobir/f12/internal/waf/attack"
)

const (
	keepTrials = 10_000

	trialsSchema = `CREATE TABLE IF NOT EXISTS trials (
  id      INTEGER PRIMARY KEY,
  site    TEXT NOT NULL,
  node    TEXT NOT NULL,
  pack    TEXT NOT NULL, -- version of the rules
  request TEXT NOT NULL, -- finds the event of the rules in use
  event   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS attacks_request ON attacks (json_extract(event, '$.request'))`

	// Both filters report within moments, but not in a fixed order.
	onlyTrial         = `pack = ? AND NOT EXISTS (SELECT 1 FROM attacks a WHERE json_extract(a.event, '$.request') = t.request)`
	onlyTrialPostgres = `pack = ? AND NOT EXISTS (SELECT 1 FROM attacks a WHERE a.request = t.request)`
)

func addTrial(ctx context.Context, tx *txn, node string, e attack.Event, raw []byte) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO trials (site, node, pack, request, event) VALUES (?, ?, ?, ?, ?)`, e.Site, node, e.Trial, e.Request, string(raw))
	return err
}

// trials lists events that only the rules on trial reported, newest first.
func (s *Store) trials(ctx context.Context, f AttackFilter) (*sql.Rows, error) {
	where, args := f.where()
	args = append(append([]any{f.Trial}, args...), f.Limit)
	return s.events.QueryContext(ctx, `SELECT id, node, event FROM trials t WHERE `+s.onlyTrial()+` AND `+where+` ORDER BY id DESC LIMIT ?`, args...)
}

func (s *Store) onlyTrial() string {
	if s.events.postgres {
		return onlyTrialPostgres
	}
	return onlyTrial
}

// CountTrial counts them.
func (s *Store) CountTrial(ctx context.Context, version string) (n int, err error) {
	err = s.events.QueryRowContext(ctx, `SELECT COUNT(*) FROM trials t WHERE `+s.onlyTrial(), version).Scan(&n)
	return n, err
}

// ForgetTrials removes the events of all other versions.
func (s *Store) ForgetTrials(ctx context.Context, except string) error {
	_, err := s.events.ExecContext(ctx, `DELETE FROM trials WHERE pack <> ?`, except)
	return err
}

func scanAttacks(rows *sql.Rows) ([]Attack, error) {
	defer rows.Close()
	out := []Attack{}
	for rows.Next() {
		var a Attack
		var raw string
		if err := rows.Scan(&a.ID, &a.Node, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &a.Event); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
