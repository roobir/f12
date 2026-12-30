package store

// What is copied from SQLite to PostgreSQL.

import (
	"context"
	"errors"
	"fmt"
)

// Sessions stay behind: everybody signs in again. The order respects references.
var (
	movedTables = []string{"objects", "snapshots", "certificates", "secrets", "users", "recovery_codes", "hosts", "join_codes",
		"audit", "incidents", "rulepacks", "rule_state", "standby"}
	eventTables = []string{"attacks", "trials", "listed"}
)

func (s *Store) copyTo(ctx context.Context, tx *txn, m Move) ([]Moved, error) {
	if used, err := hasInstallation(ctx, tx); err != nil {
		return nil, err
	} else if used {
		return nil, errors.New("there already is an F12 installation in this PostgreSQL database; use an empty one")
	}
	if _, err := tx.ExecContext(ctx, schemaInfo); err != nil {
		return nil, err
	}
	for _, step := range migrations() {
		if step.postgres == "" {
			continue
		}
		if err := step.apply(ctx, tx); err != nil {
			return nil, fmt.Errorf("create the tables: %w", err)
		}
	}
	for _, q := range []string{listedSchema, listedIndex, figuresSchema, figuresIndex} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return nil, err
		}
	}
	out := []Moved{}
	copyAll := func(from *database, tables []string) error {
		for _, name := range tables {
			t := table{name: name}
			n, err := t.copy(ctx, from, tx)
			if err != nil {
				return fmt.Errorf("copy %s: %w", name, err)
			}
			out = append(out, Moved{name, n})
			if m.copied != nil {
				m.copied(name)
			}
		}
		return nil
	}
	if err := copyAll(s.db, movedTables); err != nil {
		return nil, err
	}
	if m.Events {
		if err := copyAll(s.events, eventTables); err != nil {
			return nil, err
		}
		if err := copyAll(s.figures, []string{"figures"}); err != nil {
			return nil, err
		}
	}
	return out, s.decryptAll(ctx, tx)
}

// decryptAll reads every secret from the copy.
func (s *Store) decryptAll(ctx context.Context, tx *txn) error {
	rows, err := tx.QueryContext(ctx, `SELECT name, sealed FROM secrets`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var sealed []byte
		if err := rows.Scan(&name, &sealed); err != nil {
			return err
		}
		if _, err := s.box.Open(name, sealed); err != nil {
			return fmt.Errorf("a copied secret does not open: %w", err)
		}
	}
	return rows.Err()
}
