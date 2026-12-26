package store

// The audit log.

import (
	"context"
	"time"
)

// AuditEntry is one administrative action.
type AuditEntry struct {
	ID     int64  `json:"id"`
	At     int64  `json:"at"`
	Actor  string `json:"actor"`
	Client string `json:"client"`
	Action string `json:"action"`
	Target string `json:"target"`
}

// Audit appends an entry. The log has no update or delete path.
func (s *Store) Audit(ctx context.Context, actor, client, action, target string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO audit (at, actor, client, action, target) VALUES (?, ?, ?, ?, ?)`, time.Now().Unix(), actor, client, action, target)
	return err
}

// AuditLog lists the newest entries.
func (s *Store) AuditLog(ctx context.Context, limit int) ([]AuditEntry, error) {
	return s.audit(ctx, `ORDER BY id DESC LIMIT ?`, limit)
}

func (s *Store) audit(ctx context.Context, rest string, args ...any) ([]AuditEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, at, actor, client, action, target FROM audit `+rest, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.At, &e.Actor, &e.Client, &e.Action, &e.Target); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
