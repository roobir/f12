package crowdsec

// Reading an answer of the server piece by piece. It can be long, and a server that was taken over could make it endless.

import (
	"encoding/json"
	"errors"
	"io"
)

const (
	maxSize = 256 << 20
	// maxEntries is how many blocks F12 keeps, some 130 MB. The public lists of CrowdSec have some ten thousand.
	maxEntries = 300_000
)

// news is what changed, or everything.
type news struct {
	New     []decision
	Deleted []int64 // the IDs
	More    bool    // there were more new ones than F12 takes
	Lost    bool    // there were more deleted ones, so only a complete answer helps
}

func readNews(r io.Reader) (*news, error) {
	out, d := &news{}, json.NewDecoder(r)
	if err := next(d, '{'); err != nil {
		return nil, err
	}
	for d.More() {
		name, err := d.Token()
		if err != nil {
			return nil, err
		}
		switch name {
		case "new":
			err = each(d, func(one decision) {
				if out.More = out.More || len(out.New) >= maxEntries; !out.More {
					out.New = append(out.New, one)
				}
			})
		case "deleted":
			err = each(d, func(one decision) {
				if out.Lost = out.Lost || len(out.Deleted) >= maxEntries; !out.Lost {
					out.Deleted = append(out.Deleted, one.ID)
				}
			})
		default:
			err = d.Decode(&json.RawMessage{})
		}
		if err != nil {
			return nil, err
		}
	}
	return out, next(d, '}')
}

// each reads a list, which can also be null.
func each(d *json.Decoder, do func(decision)) error {
	start, err := d.Token()
	if err != nil || start == nil {
		return err
	}
	if start != json.Delim('[') {
		return errors.New("a list is missing")
	}
	for d.More() {
		var one decision
		if err := d.Decode(&one); err != nil {
			return err
		}
		do(one)
	}
	return next(d, ']')
}

func next(d *json.Decoder, want json.Delim) error {
	got, err := d.Token()
	if err == nil && got != want {
		err = errors.New("this is not a list of decisions")
	}
	return err
}
