package store

// Keeping the number and size of firewall events within limits.

import (
	"context"
	"errors"
	"time"
)

// trimAttacks removes the oldest events. Freed space is used again, so the file stops growing.
func trimAttacks(ctx context.Context, tx *txn, maxBytes int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM attacks WHERE id <= (SELECT MAX(id) FROM attacks) - ? OR at < ?`,
		keepAttacks, time.Now().Add(-keepAttacksFor).UnixMilli()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM trials WHERE id <= (SELECT MAX(id) FROM trials) - ?`, keepTrials); err != nil {
		return err
	}
	for {
		if used, err := eventBytes(ctx, tx, maxBytes); err != nil || used <= maxBytes {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM trials WHERE id <= (SELECT MIN(id) + (MAX(id) - MIN(id)) / 10 FROM trials)`); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM attacks WHERE id <= (SELECT MIN(id) + (MAX(id) - MIN(id)) / 10 FROM attacks)`)
		if err := affected(res, err, errors.New("there is nothing left to remove")); err != nil {
			return err
		}
	}
}

func eventBytes(ctx context.Context, tx *txn, enough int64) (used int64, err error) {
	q := `SELECT (p.page_count - f.freelist_count) * s.page_size FROM pragma_page_count p, pragma_freelist_count f, pragma_page_size s`
	if tx.postgres { // it frees space some time after a deletion, so the size of the tables is only the first, quick look
		q = `SELECT pg_total_relation_size('attacks') + pg_total_relation_size('trials')`
		if err := tx.QueryRowContext(ctx, q).Scan(&used); err != nil || used <= enough {
			return used, err
		}
		q = `SELECT (SELECT COALESCE(SUM(pg_column_size(event)), 0) FROM attacks) + (SELECT COALESCE(SUM(pg_column_size(event)), 0) FROM trials)`
	}
	err = tx.QueryRowContext(ctx, q).Scan(&used)
	return used, err
}
