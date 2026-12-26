package syslog

// Following the database. The position is stored there too, so a restart, an outage of the server and
// another control host all go on where the last message was. After a crash a few come twice.

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/roobir/f12/internal/store"
)

const saveEvery = 5 * time.Second

// position is what has been sent. Open are problems of which only the start has been.
type position struct {
	store.Marks
	Open []int64 `json:"open,omitempty"`
}

type follower struct {
	store *store.Store
	at    *position // nil until it has been read
	// seen are the marks of the round before. Only what is older is sent, because a transaction that got
	// its ID earlier may finish later.
	seen    store.Marks
	past    []past // see rewind
	changed bool
	saved   time.Time
}

func (f *follower) load(ctx context.Context) error {
	if f.at != nil {
		return nil
	}
	raw, err := f.store.Secret(ctx, positionKey)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	at := &position{}
	if err == nil {
		err = json.Unmarshal(raw, at)
	}
	if err != nil { // the export has never been on: start with what comes now
		at = &position{}
		if at.Marks, err = f.store.Newest(ctx); err != nil {
			return err
		}
		f.changed = true
	}
	f.at = at
	return nil
}

func (f *follower) save(ctx context.Context) {
	if f.at == nil || !f.changed {
		return
	}
	if err := save(ctx, f.store, positionKey, f.at); err != nil {
		slog.Error("could not save how far the syslog export is", "err", err)
		return
	}
	f.changed, f.saved = false, time.Now()
}

// skip forgets the position while the export is off, so that it starts with what is new.
func (f *follower) skip(ctx context.Context) error {
	if f.at == nil && !f.saved.IsZero() {
		return nil
	}
	f.at, f.changed, f.saved, f.seen, f.past = nil, false, time.Now(), store.Marks{}, nil
	return f.store.DeleteSecret(ctx, positionKey)
}
