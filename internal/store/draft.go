package store

// Reading the draft configuration.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/roobir/f12/internal/model"
)

// Objects lists the draft, ordered by kind and name.
func (s *Store) Objects(ctx context.Context) ([]Object, error) { return listObjects(ctx, s.db) }

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func listObjects(ctx context.Context, q querier) ([]Object, error) {
	rows, err := q.QueryContext(ctx, `SELECT kind, id, version, updated_at, body FROM objects ORDER BY kind, name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Object{}
	for rows.Next() {
		var o Object
		var body string
		if err := rows.Scan(&o.Kind, &o.ID, &o.Version, &o.UpdatedAt, &body); err != nil {
			return nil, err
		}
		o.Body = json.RawMessage(body)
		out = append(out, o)
	}
	return out, rows.Err()
}

// Draft returns the draft as a typed configuration.
func (s *Store) Draft(ctx context.Context) (*model.Config, error) { return draft(ctx, s.db) }

func draft(ctx context.Context, q querier) (*model.Config, error) {
	objects, err := listObjects(ctx, q)
	if err != nil {
		return nil, err
	}
	c := &model.Config{Settings: model.Settings{TrustedProxies: []string{}, HTTP3: true, PublicHTTPSPort: 443, TryForSecs: 10}}
	for _, o := range objects {
		if !slices.Contains(Kinds, o.Kind) {
			continue // written by a newer version, before its update was rolled back
		}
		if err := decodeInto(c, o.Kind, o.Body); err != nil {
			return nil, fmt.Errorf("%s %s: %w", o.Kind, o.ID, err)
		}
	}
	return c, nil
}

// decodeInto ignores unknown fields: after an update is rolled back, the older version must
// still be able to read a draft written by the newer one.
func decodeInto(c *model.Config, kind string, body []byte) error {
	switch kind {
	case "sites":
		return add(&c.Sites, body)
	case "pools":
		return add(&c.Pools, body)
	case "monitors":
		return add(&c.Monitors, body)
	case "rewrites":
		return add(&c.Rewrites, body)
	case "tls":
		return add(&c.TLS, body)
	case "waf":
		return add(&c.WAF, body)
	case "apps":
		return add(&c.Apps, body)
	case "endpoints":
		return add(&c.Endpoints, body)
	case "scripts":
		return add(&c.Scripts, body)
	case "identity":
		return add(&c.Identity, body)
	case "settings":
		return json.Unmarshal(body, &c.Settings)
	}
	return fmt.Errorf("unknown object kind %q", kind)
}

func add[T any](list *[]T, body []byte) error {
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		return err
	}
	*list = append(*list, v)
	return nil
}
