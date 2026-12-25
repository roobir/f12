package store

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"slices"

	"github.com/roobir/f12/internal/model"
)

// Change is one object that differs between two configurations.
type Change struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Name string `json:"name"`
	What string `json:"what"` // added, changed or removed
	// Fields are the settings that differ in a changed object.
	Fields []string `json:"fields,omitempty"`
}

// Diff lists what publishing next would do to the running configuration.
func Diff(running, next *model.Config) ([]Change, error) {
	before, err := split(running)
	if err != nil {
		return nil, err
	}
	after, err := split(next)
	if err != nil {
		return nil, err
	}
	old := map[string]named{}
	for _, o := range before {
		old[o.Kind+"/"+o.ID] = o
	}
	out := []Change{}
	for _, o := range after {
		key := o.Kind + "/" + o.ID
		was, existed := old[key]
		delete(old, key)
		if !existed {
			out = append(out, Change{Kind: o.Kind, ID: o.ID, Name: o.name, What: "added"})
		} else if !bytes.Equal(was.Body, o.Body) {
			fields, err := differences(was.Body, o.Body)
			if err != nil {
				return nil, err
			}
			out = append(out, Change{Kind: o.Kind, ID: o.ID, Name: o.name, What: "changed", Fields: fields})
		}
	}
	for _, o := range old {
		out = append(out, Change{Kind: o.Kind, ID: o.ID, Name: o.name, What: "removed"})
	}
	slices.SortFunc(out, func(a, b Change) int { return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name)) })
	return out, nil
}

// differences names the fields that are not the same in two objects.
func differences(a, b []byte) ([]string, error) {
	var before, after map[string]json.RawMessage
	if err := errors.Join(json.Unmarshal(a, &before), json.Unmarshal(b, &after)); err != nil {
		return nil, err
	}
	fields := []string{}
	for name, value := range after {
		if !bytes.Equal(before[name], value) {
			fields = append(fields, name)
		}
	}
	for name := range before {
		if _, kept := after[name]; !kept {
			fields = append(fields, name)
		}
	}
	slices.Sort(fields)
	return fields, nil
}
