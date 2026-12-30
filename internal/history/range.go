package history

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/roobir/f12/internal/store"
)

// ErrNoRange means that somebody asked for a time that F12 does not offer.
var ErrNoRange = errors.New("range must be hour, day, week or quarter")

// Every range has some 60 to 180 points, which is what a chart can show.
var ranges = map[string]struct{ length, point int64 }{
	"hour":    {3600, minute},
	"day":     {24 * 3600, quarter},
	"week":    {7 * 24 * 3600, 3600},
	"quarter": {90 * 24 * 3600, 12 * 3600},
}

// Point is one step of a chart.
type Point struct {
	At      int64 // milliseconds
	Figures Figures
}

// MarshalJSON puts the figures beside the time.
func (p Point) MarshalJSON() ([]byte, error) {
	f := maps.Clone(p.Figures)
	f["at"] = float64(p.At)
	return json.Marshal(map[string]float64(f))
}

// Series is what a chart shows. Times without a point are times without F12 or, for a host, without the host.
type Series struct {
	From   int64   `json:"from"` // milliseconds, as the others
	To     int64   `json:"to"`
	Step   int64   `json:"step"`
	Points []Point `json:"points"`
}

// Range reads the past of a subject.
func Range(ctx context.Context, st *store.Store, name, subject string, now time.Time) (Series, error) {
	r, known := ranges[name]
	if !known {
		return Series{}, ErrNoRange
	}
	to := now.Unix()
	from := to - r.length
	from += r.point - from%r.point
	out := Series{From: from * 1000, To: to * 1000, Step: r.point * 1000, Points: []Point{}}
	own, err := rowsOf(ctx, st, r.point, subject, from, to)
	if err != nil {
		return out, err
	}
	all := own
	if isSite(subject) { // its missing rows are quiet times, if F12 ran
		if all, err = rowsOf(ctx, st, r.point, All, from, to); err != nil {
			return out, err
		}
	}
	weights, sums := map[int64]float64{}, map[int64]*sum{}
	for _, row := range all {
		at := row.At - row.At%r.point
		weights[at] += float64(row.Step)
		sums[at] = &sum{}
	}
	for _, row := range own {
		if s := sums[row.At-row.At%r.point]; s != nil {
			s.add(read(row), float64(row.Step))
		}
	}
	for _, at := range slices.Sorted(maps.Keys(sums)) {
		out.Points = append(out.Points, Point{at * 1000, sums[at].over(weights[at])})
	}
	return out, nil
}

// rowsOf takes quarters of an hour where a point is longer than that, and minutes for what is not summed up yet.
func rowsOf(ctx context.Context, st *store.Store, point int64, subject string, from, to int64) ([]store.FigureRow, error) {
	rows := []store.FigureRow{}
	if point > quarter {
		_, last, err := st.FiguresSpan(ctx, quarter, All)
		if err != nil {
			return nil, err
		}
		if rows, err = st.Figures(ctx, quarter, subject, from, to); err != nil {
			return nil, err
		}
		if last > 0 {
			from = max(from, last+quarter)
		}
	}
	minutes, err := st.Figures(ctx, minute, subject, from, to)
	return append(rows, minutes...), err
}
