package syslog

// One round of following the database.

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/roobir/f12/internal/store"
)

// backlog is how much of each kind waits for the server. What is older is skipped after a long outage.
const backlog = 10_000

// next sends what is new, and returns how much it had to skip.
func (f *follower) next(ctx context.Context, s Settings, site func(id string) string, send func(message) error) (dropped int64, err error) {
	if err := f.load(ctx); err != nil {
		return 0, err
	}
	f.remember(time.Now())
	newest, err := f.store.Newest(ctx)
	if err != nil {
		return 0, err
	}
	until := f.seen
	f.seen = newest
	defer func() {
		if time.Since(f.saved) > saveEvery {
			f.save(ctx)
		}
	}()
	for _, m := range []struct{ at, until, newest *int64 }{
		{&f.at.Events, &until.Events, &newest.Events}, {&f.at.Audit, &until.Audit, &newest.Audit}, {&f.at.Attacks, &until.Attacks, &newest.Attacks}} {
		if *m.at > *m.newest { // everything was too old and is gone, so the IDs start again
			*m.at, *m.until, f.changed = 0, 0, true
		}
	}
	return dropped, errors.Join(
		step(f, s.Events, &f.at.Events, until.Events, &dropped, func(after int64) ([]store.Incident, error) {
			return f.store.IncidentsBetween(ctx, after, until.Events, batch)
		}, func(i store.Incident) (int64, error) { return i.ID, f.start(i, send) }),
		f.ends(ctx, s.Events, send),
		step(f, s.Audit, &f.at.Audit, until.Audit, &dropped, func(after int64) ([]store.AuditEntry, error) {
			return f.store.AuditBetween(ctx, after, until.Audit, batch)
		}, func(e store.AuditEntry) (int64, error) { return e.ID, send(auditEntry(e)) }),
		step(f, s.Attacks, &f.at.Attacks, until.Attacks, &dropped, func(after int64) ([]store.Attack, error) {
			return f.store.AttacksBetween(ctx, after, until.Attacks, batch)
		}, func(a store.Attack) (int64, error) { return a.ID, send(attackFound(a, site(a.Site), s.Matches)) }))
}

// step sends one kind and moves its position along.
func step[T any](f *follower, wanted bool, at *int64, until int64, dropped *int64, read func(after int64) ([]T, error), send func(T) (int64, error)) error {
	if *at >= until {
		return nil
	}
	f.changed = true
	if !wanted {
		*at = until
		return nil
	}
	if behind := until - *at - backlog; behind > 0 {
		*dropped += behind
		*at += behind
	}
	rows, err := read(*at)
	if err != nil {
		return err
	}
	for _, row := range rows {
		id, err := send(row)
		if err != nil {
			return err
		}
		*at = id
	}
	if len(rows) < batch {
		*at = until
	}
	return nil
}

func (f *follower) start(i store.Incident, send func(message) error) error {
	if err := send(event(i, false)); err != nil || i.Severity == store.Info {
		return err
	}
	f.at.Open = append(f.at.Open, i.ID)
	return nil
}

// ends tells about problems that are over.
func (f *follower) ends(ctx context.Context, wanted bool, send func(message) error) error {
	if len(f.at.Open) == 0 {
		return nil
	}
	open, err := f.store.OpenIncidents(ctx)
	if err != nil {
		return err
	}
	for _, id := range slices.Clone(f.at.Open) {
		if slices.ContainsFunc(open, func(i store.Incident) bool { return i.ID == id }) {
			continue
		}
		found, err := f.store.IncidentsBetween(ctx, id-1, id, 1)
		if err != nil {
			return err
		}
		if len(found) > 0 && wanted {
			if err := send(event(found[0], true)); err != nil {
				return err
			}
		}
		f.at.Open, f.changed = slices.DeleteFunc(f.at.Open, func(o int64) bool { return o == id }), true
	}
	return nil
}
