// Package learn works out the endpoints of an app from what people ask it for. The filter tells names, lengths and kinds of values,
// see the package waf; it never tells the values.
package learn

import (
	"maps"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/waf"
	"github.com/roobir/f12/internal/waf/attack"
)

// Shape is what one request looked like.
type Shape struct {
	Type    string // of the content, such as application/json
	Bytes   int64
	Sized   bool // the request said how large it is
	Values  []Value
	Unnamed Unnamed
}

// Unnamed says where there is more than what has a name here.
type Unnamed struct {
	Query bool `json:"query,omitempty"`
	Body  bool `json:"body,omitempty"`
}

func (u *Unnamed) add(o Unnamed) { u.Query, u.Body = u.Query || o.Query, u.Body || o.Body }

// Value is one parameter or field.
type Value struct {
	In     string // model.InQuery, or empty for the body
	Name   string
	File   bool
	Length int
	Kinds  []string // the types that it could have, beside text
}

// Split takes the shape out of an event. The rest is still there if it is something that the filter would have reported anyway.
func Split(e attack.Event) (rest *attack.Event, shape *Shape) {
	if !e.IsShape() {
		return &e, nil
	}
	parts, others, kind := map[int]string{}, []attack.Rule{}, ""
	for _, r := range e.Rules {
		if attack.IsShapeRule(r.ID) {
			parts[r.ID], kind = r.Value, r.Message
		} else {
			others = append(others, r)
		}
	}
	text := ""
	for _, id := range slices.Sorted(maps.Keys(parts)) {
		text += parts[id]
	}
	e.Rules = others
	if e.Blocked || e.Score > 0 || slices.ContainsFunc(others, decidesAlone) {
		rest = &e
	}
	s := read(text)
	size, content, _ := strings.Cut(kind, " ")
	s.Bytes, s.Sized = whole(size)
	content, _, _ = strings.Cut(content, ";")
	s.Type = strings.ToLower(strings.TrimSpace(content))
	return rest, s
}

// decidesAlone finds rules that report a request whatever its score is.
func decidesAlone(r attack.Rule) bool {
	return patch.IsRule(r.ID) || waf.IsEndpointRule(r.ID) || waf.IsCopy(r.ID) || waf.IsOwnRule(r.ID) || r.ID >= 200_000 && r.ID < 200_020
}

func typeOf(letter string) string {
	if letter == waf.Base64Letter {
		return model.TypeBase64
	}
	for _, k := range waf.Kinds {
		if k.Letter == letter {
			return k.Type
		}
	}
	return ""
}
