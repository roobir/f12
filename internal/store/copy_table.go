package store

// Copying one table, and proving that the copy is right.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const rowsAtOnce = 100

// table is one table with the columns that PostgreSQL has.
type table struct {
	name           string
	columns, kinds []string
	identity       string // the column that numbers new rows by itself
}

func (t *table) copy(ctx context.Context, from *database, tx *txn) (int, error) {
	if err := t.describe(ctx, tx); err != nil {
		return 0, err
	}
	var read digest
	batch := []any{}
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		row := `(?` + strings.Repeat(`, ?`, len(t.columns)-1) + `)`
		_, err := tx.ExecContext(ctx, `INSERT INTO `+t.name+` (`+strings.Join(t.columns, `, `)+`) VALUES `+
			row+strings.Repeat(`, `+row, len(batch)/len(t.columns)-1), batch...)
		batch = batch[:0]
		return err
	}
	err := t.each(ctx, from, func(row []any) error {
		read.add(row)
		batch = append(batch, row...)
		if len(batch) < rowsAtOnce*len(t.columns) {
			return nil
		}
		return flush()
	})
	if err := errors.Join(err, flush()); err != nil {
		return 0, err
	}
	var written digest
	if err := t.each(ctx, tx, func(row []any) error { written.add(row); return nil }); err != nil {
		return 0, err
	}
	if read != written {
		return 0, fmt.Errorf("the copy differs: %d rows became %d", read.rows, written.rows)
	}
	if t.identity != "" {
		if _, err := tx.ExecContext(ctx, `SELECT setval(pg_get_serial_sequence('`+t.name+`', '`+t.identity+`'), (SELECT COALESCE(MAX(`+t.identity+`), 0) + 1 FROM `+t.name+`), FALSE)`); err != nil {
			return 0, err
		}
	}
	return read.rows, nil
}

func (t *table) describe(ctx context.Context, tx *txn) error {
	rows, err := tx.QueryContext(ctx, `SELECT column_name, data_type, is_identity = 'YES' FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = ? ORDER BY ordinal_position`, t.name)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name, kind string
		var identity bool
		if err := rows.Scan(&name, &kind, &identity); err != nil {
			return err
		}
		t.columns, t.kinds = append(t.columns, name), append(t.kinds, kind)
		if identity {
			t.identity = name
		}
	}
	return rows.Err()
}

// each reads all rows, with the same Go types from both databases.
func (t *table) each(ctx context.Context, from querier, do func([]any) error) error {
	columns := slices.Clone(t.columns)
	if d, ok := from.(*database); ok && !d.postgres && t.name == "attacks" {
		columns[slices.Index(columns, "request")] = `COALESCE(json_extract(event, '$.request'), '')`
	}
	rows, err := from.QueryContext(ctx, `SELECT `+strings.Join(columns, `, `)+` FROM `+t.name)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		cells := make([]any, len(columns))
		for i, kind := range t.kinds {
			switch kind {
			case "bigint":
				cells[i] = new(int64)
			case "boolean":
				cells[i] = new(bool)
			case "bytea":
				cells[i] = new([]byte)
			case "text":
				cells[i] = new(sql.NullString)
			default:
				return fmt.Errorf("column %s has the unexpected type %s", t.columns[i], kind)
			}
		}
		if err := rows.Scan(cells...); err != nil {
			return err
		}
		if err := do(values(cells)); err != nil {
			return err
		}
	}
	return rows.Err()
}

func values(cells []any) []any {
	out := make([]any, len(cells))
	for i, c := range cells {
		switch c := c.(type) {
		case *int64:
			out[i] = *c
		case *bool:
			out[i] = *c
		case *[]byte:
			out[i] = *c
		case *sql.NullString:
			if c.Valid {
				out[i] = clean(c.String)
			}
		}
	}
	return out
}
