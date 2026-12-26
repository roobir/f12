package store

// Reading what is new since last time, for the syslog export.

import (
	"context"
	"errors"
)

// Marks are the newest IDs of what can be exported.
type Marks struct {
	Events  int64 `json:"events"`
	Audit   int64 `json:"audit"`
	Attacks int64 `json:"attacks"`
}

// Newest returns the marks of now; zero where there is nothing.
func (s *Store) Newest(ctx context.Context) (Marks, error) {
	var m Marks
	return m, errors.Join(
		s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM incidents`).Scan(&m.Events),
		s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM audit`).Scan(&m.Audit),
		s.events.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) FROM attacks`).Scan(&m.Attacks))
}

// IncidentsBetween lists entries after one ID up to another, oldest first.
func (s *Store) IncidentsBetween(ctx context.Context, after, upTo int64, limit int) ([]Incident, error) {
	return s.incidents(ctx, `WHERE id > ? AND id <= ? ORDER BY id LIMIT ?`, after, upTo, limit)
}

// AuditBetween is the same for the audit log.
func (s *Store) AuditBetween(ctx context.Context, after, upTo int64, limit int) ([]AuditEntry, error) {
	return s.audit(ctx, `WHERE id > ? AND id <= ? ORDER BY id LIMIT ?`, after, upTo, limit)
}

// AttacksBetween is the same for firewall events.
func (s *Store) AttacksBetween(ctx context.Context, after, upTo int64, limit int) ([]Attack, error) {
	rows, err := s.events.QueryContext(ctx, `SELECT id, node, event FROM attacks WHERE id > ? AND id <= ? ORDER BY id LIMIT ?`, after, upTo, limit)
	if err != nil {
		return nil, err
	}
	return scanAttacks(rows)
}
