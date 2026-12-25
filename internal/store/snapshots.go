package store

// Immutable configuration snapshots. Envoy only ever runs a snapshot, never the draft.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/roobir/f12/internal/model"
)

// Snapshot is one committed configuration.
type Snapshot struct {
	Seq       int64         `json:"seq"`
	SHA256    string        `json:"sha256"`
	Author    string        `json:"author"`
	Comment   string        `json:"comment"`
	CreatedAt int64         `json:"createdAt"`
	Config    *model.Config `json:"config,omitempty"`
}

// Hash returns the canonical JSON of a configuration and its SHA-256.
func Hash(c *model.Config) (string, string, error) {
	body, err := json.Marshal(c)
	sum := sha256.Sum256(body)
	return string(body), hex.EncodeToString(sum[:]), err
}

// Commit stores c as the newest snapshot. An unchanged configuration returns the current one.
func (s *Store) Commit(ctx context.Context, c *model.Config, author, comment string) (*Snapshot, error) {
	body, sum, err := Hash(c)
	if err != nil {
		return nil, err
	}
	last, err := s.Snapshot(ctx, 0)
	if err == nil && last.SHA256 == sum {
		return last, nil
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	snap := &Snapshot{SHA256: sum, Author: author, Comment: comment, CreatedAt: time.Now().Unix(), Config: c}
	return snap, s.tx(ctx, func(tx *txn) error {
		return tx.QueryRowContext(ctx, `INSERT INTO snapshots (sha256, config, author, comment, created_at) VALUES (?, ?, ?, ?, ?) RETURNING seq`,
			sum, body, author, comment, snap.CreatedAt).Scan(&snap.Seq)
	})
}

// Snapshot loads one snapshot with its configuration; seq 0 means the newest.
func (s *Store) Snapshot(ctx context.Context, seq int64) (*Snapshot, error) {
	q, args := `SELECT seq, sha256, author, comment, created_at, config FROM snapshots ORDER BY seq DESC LIMIT 1`, []any{}
	if seq > 0 {
		q, args = `SELECT seq, sha256, author, comment, created_at, config FROM snapshots WHERE seq = ?`, []any{seq}
	}
	var v Snapshot
	var body string
	if err := s.db.QueryRowContext(ctx, q, args...).Scan(&v.Seq, &v.SHA256, &v.Author, &v.Comment, &v.CreatedAt, &body); err != nil {
		return nil, notFound(err)
	}
	v.Config = &model.Config{}
	return &v, json.Unmarshal([]byte(body), v.Config)
}

// Snapshots lists the newest snapshots without their configuration.
func (s *Store) Snapshots(ctx context.Context, limit int) ([]Snapshot, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT seq, sha256, author, comment, created_at FROM snapshots ORDER BY seq DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Snapshot{}
	for rows.Next() {
		var v Snapshot
		if err := rows.Scan(&v.Seq, &v.SHA256, &v.Author, &v.Comment, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
