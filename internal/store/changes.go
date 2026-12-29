package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/roobir/f12/internal/model"
)

// change runs fn and then validates the resulting draft before committing.
func (s *Store) change(ctx context.Context, fn func(*txn) error) error {
	return s.tx(ctx, func(tx *txn) error {
		if err := fn(tx); err != nil {
			return err
		}
		c, err := draft(ctx, tx)
		if err != nil {
			return err
		}
		return c.Validate()
	})
}

// Delete removes an object unless something still refers to it.
func (s *Store) Delete(ctx context.Context, kind, id string, version int) error {
	return s.change(ctx, func(tx *txn) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM objects WHERE kind = ? AND id = ? AND version = ?`, kind, id, version)
		return affected(res, err, ErrConflict)
	})
}

// ReplaceDraft swaps the whole draft, for a rollback or to discard changes.
func (s *Store) ReplaceDraft(ctx context.Context, c *model.Config) error {
	return s.change(ctx, func(tx *txn) error { return replaceDraft(ctx, tx, c) })
}

func replaceDraft(ctx context.Context, tx *txn, c *model.Config) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM objects`); err != nil {
		return err
	}
	objects, err := split(c)
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	for _, o := range objects {
		// A fresh version from the clock, so an editor opened before the swap gets a conflict.
		if _, err := tx.ExecContext(ctx, `INSERT INTO objects (kind, id, name, version, body, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			o.Kind, o.ID, o.name, now, string(o.Body), now); err != nil {
			return err
		}
	}
	return nil
}

type named struct {
	Object
	name string
}

func split(c *model.Config) (out []named, err error) {
	push := func(kind, id, name string, v any) {
		body, e := json.Marshal(v)
		if e != nil {
			err = e
		}
		out = append(out, named{Object{Kind: kind, ID: id, Body: body}, name})
	}
	for _, v := range c.Sites {
		push("sites", v.ID, v.Name, v)
	}
	for _, v := range c.Pools {
		push("pools", v.ID, v.Name, v)
	}
	for _, v := range c.Monitors {
		push("monitors", v.ID, v.Name, v)
	}
	for _, v := range c.Rewrites {
		push("rewrites", v.ID, v.Name, v)
	}
	for _, v := range c.TLS {
		push("tls", v.ID, v.Name, v)
	}
	for _, v := range c.WAF {
		push("waf", v.ID, v.Name, v)
	}
	for _, v := range c.Apps {
		push("apps", v.ID, v.Name, v)
	}
	for _, v := range c.Endpoints {
		push("endpoints", v.ID, v.Name, v)
	}
	for _, v := range c.Scripts {
		push("scripts", v.ID, v.Name, v)
	}
	for _, v := range c.Identity {
		push("identity", v.ID, v.Name, v)
	}
	push("settings", SettingsID, SettingsID, c.Settings)
	return out, err
}
