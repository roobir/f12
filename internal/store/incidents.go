package store

// The event log: problems with sites, servers, hosts and F12 itself.

import (
	"context"
	"time"
)

const (
	keepIncidents    = 5000
	keepIncidentsFor = 180 * 24 * time.Hour
)

// Incident is one problem, from its start to its end, or news, which ends when it starts.
type Incident struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Kind     string `json:"kind"`   // of the object
	Object   string `json:"object"` // its ID
	Name     string `json:"name"`
	Message  string `json:"message"`
	Started  int64  `json:"startedAt"`
	Ended    int64  `json:"endedAt"` // 0: goes on
}

const incidentColumns = `id, code, severity, kind, object, name, message, started_at, ended_at`

// StartIncident adds a problem, returns its ID and removes the oldest ones that are over.
func (s *Store) StartIncident(ctx context.Context, i Incident) (id int64, err error) {
	return id, s.tx(ctx, func(tx *txn) error {
		if err := tx.QueryRowContext(ctx, `INSERT INTO incidents (code, severity, kind, object, name, message, started_at, ended_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			i.Code, i.Severity, i.Kind, i.Object, i.Name, i.Message, i.Started, i.Ended).Scan(&id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM incidents WHERE ended_at > 0 AND (id <= ? OR ended_at < ?)`, id-keepIncidents, time.Now().Add(-keepIncidentsFor).Unix())
		return err
	})
}

// EndIncident marks a problem as over.
func (s *Store) EndIncident(ctx context.Context, id, at int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE incidents SET ended_at = ? WHERE id = ?`, at, id)
	return err
}

// OpenIncidents lists what goes on.
func (s *Store) OpenIncidents(ctx context.Context) ([]Incident, error) {
	return s.incidents(ctx, `WHERE ended_at = 0 ORDER BY id DESC`)
}

// Incidents lists problems, newest first, from before an ID; 0 starts with the newest.
func (s *Store) Incidents(ctx context.Context, before int64, limit int) ([]Incident, error) {
	return s.incidents(ctx, `WHERE ? = 0 OR id < ? ORDER BY id DESC LIMIT ?`, before, before, limit)
}

func (s *Store) incidents(ctx context.Context, rest string, args ...any) ([]Incident, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+incidentColumns+` FROM incidents `+rest, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Incident{}
	for rows.Next() {
		var i Incident
		if err := rows.Scan(&i.ID, &i.Code, &i.Severity, &i.Kind, &i.Object, &i.Name, &i.Message, &i.Started, &i.Ended); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// CanSave tries whether settings can be stored, by writing what is there already.
func (s *Store) CanSave(ctx context.Context) error {
	return s.tx(ctx, func(tx *txn) error {
		_, err := tx.ExecContext(ctx, `UPDATE schema_info SET version = version`)
		return err
	})
}

// Engine names the kind of database.
func (s *Store) Engine() string {
	if s.db.postgres {
		return "postgres"
	}
	return "sqlite"
}
