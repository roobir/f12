package store

// One-time codes: whether a user needs them, and that each works only once.

import (
	"context"
)

// SecondFactor is what turning one-time codes on stores.
type SecondFactor struct {
	Secret   []byte   // shared with the user's authenticator app
	Step     int64    // of the code that proved the app works
	Recovery []string // hashes
}

func codeSecret(userID string) string { return "users/" + userID + "/codes" }

// EnableSecondFactor turns one-time codes on. It returns ErrConflict if they already are, and ends
// all sessions but the one with the hash keep, as those began without a code.
func (s *Store) EnableSecondFactor(ctx context.Context, userID string, f SecondFactor, keep string) error {
	return s.tx(ctx, func(tx *txn) error {
		res, err := tx.ExecContext(ctx, `UPDATE users SET second_factor = TRUE, code_step = ? WHERE id = ? AND NOT second_factor`, f.Step, userID)
		if err := affected(res, err, ErrConflict); err != nil {
			return err
		}
		if err := s.setSecret(ctx, tx, codeSecret(userID), f.Secret); err != nil {
			return err
		}
		if err := putRecoveryCodes(ctx, tx, userID, f.Recovery); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?`, userID, keep)
		return err
	})
}

// DisableSecondFactor lets the user sign in with only a password, and ends all sessions but keep.
func (s *Store) DisableSecondFactor(ctx context.Context, userID, keep string) error {
	return s.tx(ctx, func(tx *txn) error {
		res, err := tx.ExecContext(ctx, `UPDATE users SET second_factor = FALSE, code_step = 0 WHERE id = ?`, userID)
		if err := affected(res, err, ErrNotFound); err != nil {
			return err
		}
		if err := forgetCodes(ctx, tx, userID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?`, userID, keep)
		return err
	})
}

func forgetCodes(ctx context.Context, tx *txn, userID string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM secrets WHERE name = ?`, codeSecret(userID)); err != nil {
		return err
	}
	return putRecoveryCodes(ctx, tx, userID, nil)
}

// CodeSecret returns the secret that a user's one-time codes are made from.
func (s *Store) CodeSecret(ctx context.Context, userID string) ([]byte, error) {
	return s.Secret(ctx, codeSecret(userID))
}

// UseCodeStep marks the code of a time step as used. ErrNotFound means that it, or a newer one,
// already was, so someone who saw a code being typed cannot use it again.
func (s *Store) UseCodeStep(ctx context.Context, userID string, step int64) error {
	res, err := s.db.ExecContext(ctx, `UPDATE users SET code_step = ? WHERE id = ? AND second_factor AND code_step < ?`, step, userID, step)
	return affected(res, err, ErrNotFound)
}

// UseRecoveryCode uses up a recovery code, or returns ErrNotFound.
func (s *Store) UseRecoveryCode(ctx context.Context, userID, hash string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ? AND hash = ?`, userID, hash)
	return affected(res, err, ErrNotFound)
}

// SetRecoveryCodes replaces all recovery codes of a user.
func (s *Store) SetRecoveryCodes(ctx context.Context, userID string, hashes []string) error {
	return s.tx(ctx, func(tx *txn) error { return putRecoveryCodes(ctx, tx, userID, hashes) })
}

func putRecoveryCodes(ctx context.Context, tx *txn, userID string, hashes []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ?`, userID); err != nil {
		return err
	}
	for _, h := range hashes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes (hash, user_id) VALUES (?, ?)`, h, userID); err != nil {
			return err
		}
	}
	return nil
}

// RecoveryCodesLeft counts the unused recovery codes of a user.
func (s *Store) RecoveryCodesLeft(ctx context.Context, userID string) (n int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM recovery_codes WHERE user_id = ?`, userID).Scan(&n)
	return n, err
}
