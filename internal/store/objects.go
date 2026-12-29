package store

// Writing the draft configuration, one row per object. Every change is checked against the whole
// configuration inside its transaction, so the draft is valid at all times.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/roobir/f12/internal/model"
)

// Kinds are the object kinds that can be edited.
var Kinds = []string{"sites", "pools", "monitors", "rewrites", "tls", "waf", "apps", "endpoints", "scripts", "identity", "settings"}

var idRE = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

// SettingsID is the ID of the single settings object.
const SettingsID = "settings"

// Object is one stored document with its optimistic-lock version.
type Object struct {
	Kind      string          `json:"kind"`
	ID        string          `json:"id"`
	Version   int             `json:"version"`
	UpdatedAt int64           `json:"updatedAt"`
	Body      json.RawMessage `json:"body"`
}

// Put creates an object (version 0) or replaces the version the caller read.
func (s *Store) Put(ctx context.Context, o Object) error {
	return s.PutAll(ctx, []Object{o})
}

// PutAll saves several objects as one change, e.g. a site and its pool from Quick mode.
func (s *Store) PutAll(ctx context.Context, objects []Object) error {
	return s.change(ctx, func(tx *txn) error {
		for _, o := range objects {
			if err := put(ctx, tx, o); err != nil {
				return err
			}
		}
		return nil
	})
}

func put(ctx context.Context, tx *txn, o Object) error {
	// IDs become part of Envoy resource and statistic names.
	if !slices.Contains(Kinds, o.Kind) || !idRE.MatchString(o.ID) {
		return model.Problems{{Kind: o.Kind, ID: o.ID, Message: "Unknown object type or malformed ID"}}
	}
	if err := checkFields(o.Kind, o.Body); err != nil {
		return model.Problems{{Kind: o.Kind, ID: o.ID, Message: "Not understood: " + err.Error()}}
	}
	var head struct{ ID, Name string }
	if err := json.Unmarshal(o.Body, &head); err != nil {
		return err
	}
	name := strings.TrimSpace(head.Name)
	if o.Kind == "settings" {
		o.ID, head.ID, name = SettingsID, SettingsID, SettingsID
	}
	if head.ID != o.ID || name == "" {
		return model.Problems{{Kind: o.Kind, ID: o.ID, Field: "name", Message: "Enter a name"}}
	}
	now := time.Now().Unix()
	if o.Version == 0 {
		var taken int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM objects WHERE kind = ? AND (name = ? OR id = ?)`, o.Kind, name, o.ID).Scan(&taken)
		if err == nil {
			return model.Problems{{Kind: o.Kind, ID: o.ID, Field: "name", Message: fmt.Sprintf("The name %q is already used", name)}}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO objects (kind, id, name, version, body, updated_at) VALUES (?, ?, ?, 1, ?, ?)`, o.Kind, o.ID, name, string(o.Body), now)
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE objects SET name = ?, version = version + 1, body = ?, updated_at = ? WHERE kind = ? AND id = ? AND version = ?`,
		name, string(o.Body), now, o.Kind, o.ID, o.Version)
	return affected(res, err, ErrConflict)
}

// checkFields rejects misspelled fields from clients, which would otherwise be lost silently.
func checkFields(kind string, body []byte) error {
	target := map[string]any{"sites": &model.Site{}, "pools": &model.Pool{}, "monitors": &model.Monitor{},
		"rewrites": &model.RewriteProfile{}, "tls": &model.TLSProfile{}, "waf": &model.WAFProfile{}, "identity": &model.IdentityProvider{}, "scripts": &model.Script{}, "apps": &model.App{}, "endpoints": &model.EndpointList{},
		"settings": &model.Settings{}}[kind]
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	return d.Decode(target)
}
