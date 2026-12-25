package store

// Sign-in sessions.

import (
	"context"
	"time"
)

// AddSession stores a session by token hash, notes the sign-in and clears expired sessions.
func (s *Store) AddSession(ctx context.Context, tokenHash, userID string, expires time.Time) error {
	now := time.Now().Unix()
	return s.tx(ctx, func(tx *txn) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET last_sign_in = ? WHERE id = ?`, now, userID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`, tokenHash, userID, expires.Unix())
		return err
	})
}

// SessionUser returns the user of a live session.
func (s *Store) SessionUser(ctx context.Context, tokenHash string) (*User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users u JOIN sessions t ON t.user_id = u.id
		WHERE t.token_hash = ? AND t.expires_at > ?`, tokenHash, time.Now().Unix()))
}

// DeleteSession signs a session out.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}
