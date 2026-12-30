package history

// From minutes to quarters of an hour, and forgetting what is too old.

import (
	"context"
	"encoding/json"
	"time"

	"github.com/roobir/f12/internal/store"
)

// rollUp sums up every quarter that is over. After a pause it catches up, as long as the minutes are still there.
func (r *Recorder) rollUp(ctx context.Context, now int64) error {
	end := now - minute // a minute is only stored after it is over
	end -= end % quarter
	if r.rolled == 0 {
		first, last, err := r.store.FiguresSpan(ctx, minute, All)
		if err != nil || last == 0 {
			return err
		}
		_, done, err := r.store.FiguresSpan(ctx, quarter, All)
		if err != nil {
			return err
		}
		r.rolled = first - first%quarter
		if done > 0 {
			r.rolled = max(r.rolled, done+quarter)
		}
	}
	// A clock that was wrong for a while leaves moments that are far away, or still to come.
	r.rolled = max(r.rolled, end-int64(keepMinutes/time.Second))
	if r.rolled > end+quarter {
		if err := r.store.DropFigures(ctx, now+minute); err != nil {
			return err
		}
		r.rolled = end
	}
	if r.rolled >= end {
		return nil
	}
	for at := r.rolled; at < end; at += quarter {
		rows, err := r.store.AllFigures(ctx, minute, at, at+quarter)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			continue
		}
		if err := r.store.SaveFigures(ctx, together(rows, at)); err != nil {
			return err
		}
		r.rolled = at + quarter
	}
	r.rolled = end
	if err := r.store.TrimFigures(ctx, minute, now-int64(keepMinutes/time.Second), mostRows); err != nil {
		return err
	}
	return r.store.TrimFigures(ctx, quarter, now-int64(keepQuarters/time.Second), mostRows)
}

// together makes one row for each subject.
func together(rows []store.FigureRow, at int64) []store.FigureRow {
	sums := map[string]*sum{All: {}}
	for _, row := range rows {
		if sums[row.Subject] == nil {
			sums[row.Subject] = &sum{}
		}
		sums[row.Subject].add(read(row), 1)
	}
	out := make([]store.FigureRow, 0, len(sums))
	for subject, s := range sums {
		weight := s.weight
		if isSite(subject) {
			weight = sums[All].weight
		}
		out = append(out, store.FigureRow{Step: quarter, Subject: subject, At: at, Figures: s.over(weight).String()})
	}
	return out
}

// read ignores a row that is damaged.
func read(row store.FigureRow) Figures {
	f := Figures{}
	if err := json.Unmarshal([]byte(row.Figures), &f); err != nil {
		return Figures{}
	}
	return f
}
