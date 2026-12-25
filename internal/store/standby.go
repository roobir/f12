package store

// Which hosts are on standby.

import "context"

// SetStandby puts a host on standby or back in service.
func (s *Store) SetStandby(ctx context.Context, host string, on bool) error {
	statement := `DELETE FROM standby WHERE host = ?`
	if on {
		statement = `INSERT INTO standby (host) VALUES (?) ON CONFLICT DO NOTHING`
	}
	_, err := s.db.ExecContext(ctx, statement, host)
	return err
}

// Standby lists the hosts on standby.
func (s *Store) Standby(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT host FROM standby ORDER BY host`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var host string
		if err := rows.Scan(&host); err != nil {
			return nil, err
		}
		out = append(out, host)
	}
	return out, rows.Err()
}
