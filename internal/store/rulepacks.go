package store

// Firewall rules: every pack that is or was in use, and which one does what.

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// keepUnused is how many packs stay for going back.
const keepUnused = 3

// Where a pack came from.
const (
	RulesFromImage = "image"
	RulesFromFeed  = "feed"
	RulesFromFile  = "file"
)

// Rulepack is a stored pack without its content.
type Rulepack struct {
	Version string
	Digest  string
	Source  string
	UsedAt  int64
}

// RuleState says which pack protects and which one is on trial.
type RuleState struct {
	Active    string
	Staged    string // empty when none is
	EnforceAt int64
	Accepted  []int
}

// AddRulepack stores a pack.
func (s *Store) AddRulepack(ctx context.Context, p Rulepack, archive []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO rulepacks (version, digest, source, used_at, archive) VALUES (?, ?, ?, ?, ?)`,
		p.Version, p.Digest, p.Source, time.Now().Unix(), archive)
	return err
}

// Rulepacks lists all packs, the last used first.
func (s *Store) Rulepacks(ctx context.Context) ([]Rulepack, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT version, digest, source, used_at FROM rulepacks ORDER BY used_at DESC, rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rulepack{}
	for rows.Next() {
		var p Rulepack
		if err := rows.Scan(&p.Version, &p.Digest, &p.Source, &p.UsedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RulepackArchive returns the content of a pack.
func (s *Store) RulepackArchive(ctx context.Context, version string) ([]byte, error) {
	var out []byte
	err := s.db.QueryRowContext(ctx, `SELECT archive FROM rulepacks WHERE version = ?`, version).Scan(&out)
	return out, notFound(err)
}

// RuleState returns ErrNotFound before the first start with rules.
func (s *Store) RuleState(ctx context.Context) (*RuleState, error) {
	var st RuleState
	var staged sql.NullString
	var accepted string
	err := s.db.QueryRowContext(ctx, `SELECT active, staged, enforce_at, accepted FROM rule_state`).Scan(&st.Active, &staged, &st.EnforceAt, &accepted)
	if err != nil {
		return nil, notFound(err)
	}
	st.Staged = staged.String
	return &st, json.Unmarshal([]byte(accepted), &st.Accepted)
}

// SetRuleState changes the state and forgets packs that have not been used for longest.
func (s *Store) SetRuleState(ctx context.Context, st RuleState) error {
	accepted, err := json.Marshal(append([]int{}, st.Accepted...))
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx *txn) error {
		// What stops being used now is the best candidate for going back.
		if _, err := tx.ExecContext(ctx, `UPDATE rulepacks SET used_at = ? WHERE version IN (SELECT active FROM rule_state)`, time.Now().Unix()); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO rule_state (one, active, staged, enforce_at, accepted) VALUES (1, ?, ?, ?, ?)
			ON CONFLICT (one) DO UPDATE SET active = excluded.active, staged = excluded.staged, enforce_at = excluded.enforce_at, accepted = excluded.accepted`,
			st.Active, sql.NullString{String: st.Staged, Valid: st.Staged != ""}, st.EnforceAt, string(accepted)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM rulepacks WHERE version NOT IN (?, ?) AND version NOT IN
			(SELECT version FROM rulepacks WHERE version NOT IN (?, ?) ORDER BY used_at DESC, rowid DESC LIMIT ?)`,
			st.Active, st.Staged, st.Active, st.Staged, keepUnused)
		return err
	})
}
