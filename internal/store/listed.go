package store

// Requests from addresses that CrowdSec lists. One of them can send thousands, so there is one row for each hour,
// site, address and host, with the newest requests only. They never mix with the attacks, which would lose their place.

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"
)

const (
	keepListed    = 20_000 // rows
	keepListedFor = keepAttacksFor
	// ListedSamples is how many requests a row keeps.
	ListedSamples = 5
)

// Created with F12 and not by a step of the schema, so that the version before still opens the database.
const listedSchema = `CREATE TABLE IF NOT EXISTS listed (
  hour     BIGINT NOT NULL, -- Unix milliseconds of its start
  site     TEXT NOT NULL,
  client   TEXT NOT NULL,
  node     TEXT NOT NULL,   -- host that saw it; empty for the control host itself
  blocked  BIGINT NOT NULL,
  watched  BIGINT NOT NULL, -- would have been blocked, but F12 was only watching
  first_at BIGINT NOT NULL,
  last_at  BIGINT NOT NULL,
  network  TEXT NOT NULL,
  origin   TEXT NOT NULL,
  scenario TEXT NOT NULL,
  requests TEXT NOT NULL,   -- as JSON, newest first
  PRIMARY KEY (hour, site, client, node)
)`

const listedIndex = `CREATE INDEX IF NOT EXISTS listed_last ON listed (last_at)`

// ListedRequest is one request of a listed address.
type ListedRequest struct {
	At      int64  `json:"at"`
	Request string `json:"request"` // the support ID
	Host    string `json:"host"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Node    string `json:"node,omitempty"`
	Blocked bool   `json:"blocked"`
}

// Listed sums up the requests of one address to one site.
type Listed struct {
	Site     string `json:"site"`
	Client   string `json:"client"`
	Blocked  int64  `json:"blocked"`
	Watched  int64  `json:"watched"`
	First    int64  `json:"first"`
	Last     int64  `json:"last"`
	Network  string `json:"network"`
	Origin   string `json:"origin"`
	Scenario string `json:"scenario"`

	Node     string          `json:"-"`
	Requests []ListedRequest `json:"-"` // newest first
}

func hourOf(at int64) int64 { return at - at%time.Hour.Milliseconds() }

// AddListed adds requests to the row of their hour. Each entry belongs to one hour.
func (s *Store) AddListed(ctx context.Context, entries []Listed) error {
	return inTx(ctx, s.events, func(tx *txn) error {
		for _, l := range entries {
			if err := addListed(ctx, tx, l); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM listed WHERE last_at < ?`, time.Now().Add(-keepListedFor).UnixMilli()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM listed WHERE last_at <= (SELECT last_at FROM listed ORDER BY last_at DESC LIMIT 1 OFFSET ?)`, keepListed)
		return err
	})
}

func addListed(ctx context.Context, tx *txn, l Listed) error {
	hour := hourOf(l.Last)
	var before string
	err := notFound(tx.QueryRowContext(ctx, `SELECT requests FROM listed WHERE hour = ? AND site = ? AND client = ? AND node = ?`,
		hour, l.Site, l.Client, l.Node).Scan(&before))
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	requests := l.Requests
	if before != "" {
		var old []ListedRequest
		if err := json.Unmarshal([]byte(before), &old); err != nil {
			return err
		}
		requests = slices.Concat(requests, old)
	}
	raw, err := json.Marshal(requests[:min(len(requests), ListedSamples)])
	if err != nil {
		return err
	}
	// Without a reason the list has changed since the request, so an earlier reason is better.
	_, err = tx.ExecContext(ctx, `INSERT INTO listed (hour, site, client, node, blocked, watched, first_at, last_at, network, origin, scenario, requests)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (hour, site, client, node) DO UPDATE SET blocked = listed.blocked + excluded.blocked, watched = listed.watched + excluded.watched,
		last_at = CASE WHEN excluded.last_at > listed.last_at THEN excluded.last_at ELSE listed.last_at END, requests = excluded.requests,
		network = CASE WHEN excluded.network = '' THEN listed.network ELSE excluded.network END,
		origin = CASE WHEN excluded.network = '' THEN listed.origin ELSE excluded.origin END,
		scenario = CASE WHEN excluded.network = '' THEN listed.scenario ELSE excluded.scenario END`,
		hour, l.Site, l.Client, l.Node, l.Blocked, l.Watched, l.First, l.Last, l.Network, l.Origin, l.Scenario, string(raw))
	return err
}
