package store

// Reading what CrowdSec kept out.

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"
)

// ListedFilter selects addresses. Empty fields select all.
type ListedFilter struct {
	Site, Client  string
	Offset, Limit int
}

// ListedVisitors sums up the requests by address and site, newest first.
func (s *Store) ListedVisitors(ctx context.Context, f ListedFilter) ([]Listed, error) {
	rows, err := s.events.QueryContext(ctx, `SELECT site, client, blocked, watched, first_at, last_at, network, origin, scenario FROM (
		SELECT site, client, network, origin, scenario, last_at, MIN(first_at) OVER one AS first_at,
			CAST(SUM(blocked) OVER one AS BIGINT) AS blocked, CAST(SUM(watched) OVER one AS BIGINT) AS watched,
			ROW_NUMBER() OVER (PARTITION BY site, client ORDER BY last_at DESC, node) AS place
		FROM listed WHERE (? = '' OR site = ?) AND (? = '' OR client = ?) WINDOW one AS (PARTITION BY site, client)
	) t WHERE place = 1 ORDER BY last_at DESC, site, client LIMIT ? OFFSET ?`, f.Site, f.Site, f.Client, f.Client, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Listed{}
	for rows.Next() {
		var l Listed
		if err := rows.Scan(&l.Site, &l.Client, &l.Blocked, &l.Watched, &l.First, &l.Last, &l.Network, &l.Origin, &l.Scenario); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ListedRequests returns the newest requests of one address to one site.
func (s *Store) ListedRequests(ctx context.Context, site, client string, limit int) ([]ListedRequest, error) {
	rows, err := s.events.QueryContext(ctx, `SELECT node, requests FROM listed WHERE site = ? AND client = ? ORDER BY last_at DESC LIMIT ?`, site, client, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ListedRequest{}
	for rows.Next() {
		var node, raw string
		var part []ListedRequest
		if err := rows.Scan(&node, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &part); err != nil {
			return nil, err
		}
		for _, r := range part {
			r.Node = node
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b ListedRequest) int { return cmp.Compare(b.At, a.At) })
	return out[:min(len(out), limit)], rows.Err()
}

// ListedByRequest finds the address and site of a support ID, which the caller has checked. It returns ErrNotFound
// if the request was not among the newest of its hour.
func (s *Store) ListedByRequest(ctx context.Context, id string) (Listed, error) {
	var l Listed
	err := s.events.QueryRowContext(ctx, `SELECT site, client FROM listed WHERE requests LIKE ? LIMIT 1`, `%"request":"`+id+`"%`).Scan(&l.Site, &l.Client)
	if err != nil {
		return l, notFound(err)
	}
	found, err := s.ListedVisitors(ctx, ListedFilter{Site: l.Site, Client: l.Client, Limit: 1})
	if err != nil || len(found) == 0 {
		return l, cmp.Or(err, ErrNotFound)
	}
	return found[0], nil
}

// ListedCount sums up a site.
type ListedCount struct {
	Site    string `json:"site"`
	Blocked int64  `json:"blocked"`
	Watched int64  `json:"watched"`
}

// ListedCounts sums up all sites.
type ListedCounts struct {
	Addresses int64         `json:"addresses"`
	Sites     []ListedCount `json:"sites"`
}

// ListedCounts sums up requests since the hour of a moment.
func (s *Store) ListedCounts(ctx context.Context, since time.Time) (ListedCounts, error) {
	from, out := hourOf(since.UnixMilli()), ListedCounts{Sites: []ListedCount{}}
	if err := s.events.QueryRowContext(ctx, `SELECT COUNT(DISTINCT client) FROM listed WHERE hour >= ?`, from).Scan(&out.Addresses); err != nil {
		return out, err
	}
	rows, err := s.events.QueryContext(ctx, `SELECT site, CAST(SUM(blocked) AS BIGINT), CAST(SUM(watched) AS BIGINT) FROM listed WHERE hour >= ? GROUP BY site ORDER BY site`, from)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var c ListedCount
		if err := rows.Scan(&c.Site, &c.Blocked, &c.Watched); err != nil {
			return out, err
		}
		out.Sites = append(out.Sites, c)
	}
	return out, rows.Err()
}
