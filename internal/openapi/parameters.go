package openapi

// Which parameters an operation has.

import (
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// The filter has its own rules for these headers, or nobody writes them down completely.
var ownHeaders = []string{"accept", "content-type", "authorization", "content-length", "cookie", "host"}

// parameters lists those of an operation, which replace those of its path.
func (d *document) parameters(item, op object) []object {
	var out []object
	at := map[string]int{}
	for _, from := range []object{item, op} {
		for _, x := range list(from, "parameters") {
			p := d.follow(x)
			if p == nil {
				continue
			}
			key := text(p, "in") + " " + text(p, "name")
			if i, seen := at[key]; seen {
				out[i] = p
				continue
			}
			at[key] = len(out)
			out = append(out, p)
		}
	}
	return out
}

// keys adds parameters of the address that carry a key, as they stand elsewhere in a description.
func (d *document) keys(op object, e *model.Endpoint) {
	needs := list(op, "security")
	if _, own := op["security"]; !own {
		needs = list(d.root, "security")
	}
	for _, x := range needs {
		m, _ := x.(object)
		for _, name := range sorted(m) {
			s := d.follow(sub(sub(d.root, "components"), "securitySchemes")[name])
			if d.old {
				s = d.follow(sub(d.root, "securityDefinitions")[name])
			}
			key := text(s, "name")
			if text(s, "type") == "apiKey" && text(s, "in") == "query" && model.ParameterName(key) &&
				!slices.ContainsFunc(e.Parameters, func(p model.Parameter) bool { return p.In == model.InQuery && p.Name == key }) {
				e.Parameters = append(e.Parameters, model.Parameter{Name: key, In: model.InQuery, Type: model.TypeText})
			}
		}
	}
}

// values fills in the parameters of an endpoint. Swagger 2 has the fields of forms and the body among them, which come back.
func (d *document) values(e *model.Endpoint, item, op object, names map[string]string) (fields []model.Parameter, body object) {
	where := e.Methods[0] + " " + e.Path
	for _, p := range d.parameters(item, op) {
		name, in := text(p, "name"), text(p, "in")
		schema := p
		if s, has := p["schema"]; has {
			schema = d.follow(s)
		}
		switch in {
		case "body":
			body = p
			continue
		case "formData":
			f := d.parameter(name, "", schema, where)
			if f.Many && text(p, "collectionFormat") != "multi" {
				f = model.Parameter{Name: name, Type: model.TypeText} // one value with commas
			}
			if text(p, "type") == "file" {
				f = model.Parameter{Name: name, Type: model.TypeFile}
			}
			f.Required = yes(p, "required")
			fields = append(fields, f)
			continue
		case model.InPath:
			name = names[name]
		case model.InHeader:
			if slices.Contains(ownHeaders, strings.ToLower(name)) {
				continue
			}
		}
		if kind(schema) == "object" || text(p, "style") == "deepObject" {
			d.note("%s: the parameter %s is an object with names of its own, so other parameters are allowed there", where, name)
			e.AnyParameter = true
			continue
		}
		q := d.parameter(name, in, schema, where)
		if explode, set := p["explode"].(bool); q.Many && (set && !explode || in == model.InPath || in == model.InHeader || d.old && text(p, "collectionFormat") != "multi") {
			q = model.Parameter{Name: name, In: in, Type: model.TypeText} // one value with commas
		}
		if !model.ParameterName(name) {
			d.note("%s: the parameter %s has a name that F12 cannot use", where, name)
			e.AnyParameter = e.AnyParameter || in == model.InQuery
			continue
		}
		q.Required = in != model.InPath && yes(p, "required")
		e.Parameters = append(e.Parameters, q)
	}
	return fields, body
}
