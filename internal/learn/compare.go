package learn

// Comparing a suggestion with the list that is there.

import (
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

// covering returns the number of the endpoint of a list that takes such requests, or -1. That is the one the filter would choose. If
// one has the same address, but not for this kind of number or text, it is that one, and fits is false.
func covering(l *model.EndpointList, e model.Endpoint) (i int, fits bool) {
	if l == nil {
		return -1, false
	}
	if i := waf.Choose(l, waf.Example(e), e.Methods[0]); i >= 0 {
		return i, true
	}
	return slices.IndexFunc(l.Endpoints, func(x model.Endpoint) bool {
		return strings.Contains(x.Path, "{") && waf.Shape(x.Path) == waf.Shape(e.Path) && slices.Contains(x.Methods, e.Methods[0])
	}), false
}

// extend adds what was seen and is missing. It never takes anything away.
func (s *Suggestion) extend(p *Page, seen model.Endpoint, list *model.EndpointList, fits bool) (changed bool) {
	have := &s.Endpoint
	have.Parameters = slices.Clone(have.Parameters)
	if !fits { // a part of the address can be any text
		changed = loosen(have, seen)
	}
	if !have.AnyParameter {
		if seen.AnyParameter {
			have.AnyParameter, changed = true, true
		}
		for _, p := range seen.Parameters {
			if p.In == model.InQuery && !has(have.Parameters, p) && len(have.Parameters) < model.MaxParameters {
				p.Required = false // it is new, so others came without it
				have.Parameters, changed = append(have.Parameters, p), true
			}
		}
	}
	if seen.Body == nil {
		return changed
	}
	if have.Body == nil {
		body := *seen.Body
		body.Schema = ""
		have.Body = &body
		return true
	}
	return s.extendBody(p, *seen.Body, list) || changed
}

// loosen lets those parts of an address be any text that were seen as something else.
func loosen(have *model.Endpoint, seen model.Endpoint) bool {
	names, others, before := waf.PathNames(have.Path), waf.PathNames(seen.Path), len(have.Parameters)
	have.Parameters = slices.DeleteFunc(have.Parameters, func(p model.Parameter) bool {
		at := slices.Index(names, p.Name)
		if p.In != model.InPath || at < 0 || at >= len(others) {
			return false
		}
		same := func(x model.Parameter) bool { return x.In == model.InPath && x.Name == others[at] && x.Type == p.Type }
		return p.Pattern != "" || len(p.Values) > 0 || !slices.ContainsFunc(seen.Parameters, same)
	})
	return len(have.Parameters) < before
}

func (s *Suggestion) extendBody(p *Page, seen model.Body, list *model.EndpointList) (changed bool) {
	body := *s.Endpoint.Body
	body.Types, body.Fields = slices.Clone(body.Types), slices.Clone(body.Fields)
	for _, t := range seen.Types {
		if !waf.TakesType(body.Types, t) {
			body.Types, changed = append(body.Types, t), true
		}
	}
	if body.MaxKB > 0 && p.Bytes > int64(body.MaxKB)<<10 {
		body.MaxKB, changed = roomFor(p.Bytes), true
	}
	if !body.AnyField && slices.ContainsFunc(seen.Types, func(t string) bool { return strings.Contains(t, "form") }) {
		if seen.AnyField {
			body.AnyField, changed = true, true
		}
		for _, f := range seen.Fields {
			if !has(body.Fields, f) && len(body.Fields) < model.MaxParameters {
				f.Required = false
				body.Fields, changed = append(body.Fields, f), true
			}
		}
	}
	if body.Schema != "" {
		schema := s.Schema
		if schema == nil {
			schema = list.Schemas[body.Schema]
		}
		if wider, is := widen(schema, p.inJSON(), p.Unnamed.Body); is {
			s.Schema, changed = wider, true
		}
	}
	s.Endpoint.Body = &body
	return changed
}

// inJSON lists the fields of JSON that were seen.
func (p *Page) inJSON() (out []*Field) {
	for _, key := range sortedKeys(p.Fields) {
		if f := p.Fields[key]; f.In == "" && strings.HasPrefix(f.Name, "json.") {
			out = append(out, f)
		}
	}
	return out
}

func has(list []model.Parameter, p model.Parameter) bool {
	return slices.ContainsFunc(list, func(x model.Parameter) bool { return x.Name == p.Name && x.In == p.In })
}
