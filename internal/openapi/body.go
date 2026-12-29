package openapi

// Bodies of requests, in both generations of descriptions.

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/learn"
	"github.com/roobir/f12/internal/model"
)

type rawJSON = json.RawMessage

// maxSchemas is for all schemas of a list together, in bytes. The API takes twice as much, see MaxFile.
const maxSchemas = 8 << 20

func (d *document) body(e *model.Endpoint, request object, schemas map[string]rawJSON) {
	content := sub(request, "content")
	e.Body = &model.Body{Required: yes(request, "required")}
	where := e.Methods[0] + " " + e.Path
	inJSON := []any{}
	for _, t := range sorted(content) {
		m, _ := content[t].(object)
		short, _, _ := strings.Cut(strings.ToLower(t), ";")
		if short = strings.TrimSpace(short); !model.ContentType(short) {
			d.note("%s: %s is no content type that F12 knows", where, t)
			continue
		}
		e.Body.Types = append(e.Body.Types, short)
		switch {
		case isJSON(short):
			s := m["schema"]
			if s == nil {
				s = true // anything
			}
			if !slices.ContainsFunc(inJSON, func(x any) bool { return reflect.DeepEqual(x, s) }) {
				inJSON = append(inJSON, s)
			}
		case strings.Contains(short, "form"):
			fields, others := d.fields(m["schema"], where)
			d.form(e, fields, others || m["schema"] == nil, where)
		}
	}
	switch {
	case len(inJSON) == 1:
		d.schemaFor(e, inJSON[0], schemas)
	case len(inJSON) > 1 && !slices.Contains(inJSON, any(true)): // the filter compares all kinds of JSON with one schema
		d.schemaFor(e, object{"anyOf": inJSON}, schemas)
	}
	if len(e.Body.Types) == 0 {
		e.Body = &model.Body{Types: []string{"*/*"}, AnyField: true}
		d.note("%s takes content, but the file does not say of which type", where)
	}
}

func (d *document) form(e *model.Endpoint, fields []model.Parameter, others bool, where string) {
	e.Body.AnyField = e.Body.AnyField || others
	have := map[string]bool{}
	for _, f := range e.Body.Fields {
		have[f.Name] = true
	}
	for _, f := range fields {
		if have[f.Name] {
			continue
		}
		have[f.Name] = true
		if !model.ParameterName(f.Name) || len(e.Body.Fields) >= model.MaxParameters {
			e.Body.AnyField = true
			d.note("%s: the form has too many fields, or one with a name that F12 cannot use, so others are allowed", where)
			continue
		}
		e.Body.Fields = append(e.Body.Fields, f)
	}
}

func (d *document) oldBody(e *model.Endpoint, op, body object, fields []model.Parameter, schemas map[string]rawJSON) {
	if body == nil && fields == nil {
		return
	}
	types := list(op, "consumes")
	if types == nil {
		types = list(d.root, "consumes")
	}
	e.Body = &model.Body{Required: yes(body, "required")}
	for _, t := range types {
		if t, _ := t.(string); model.ContentType(strings.ToLower(t)) {
			e.Body.Types = append(e.Body.Types, strings.ToLower(t))
		}
	}
	if fields != nil {
		if len(e.Body.Types) == 0 {
			e.Body.Types = []string{"application/x-www-form-urlencoded", "multipart/form-data"}
		}
		d.form(e, fields, false, e.Methods[0]+" "+e.Path)
		return
	}
	if len(e.Body.Types) == 0 {
		e.Body.Types = []string{"application/json"}
	}
	d.schemaFor(e, body["schema"], schemas)
}

func (d *document) schemaFor(e *model.Endpoint, schema any, schemas map[string]rawJSON) {
	if d.size > maxSchemas {
		d.note("the schemas are too large together, so the content of some endpoints, such as %s %s, is only searched for attacks", e.Methods[0], e.Path)
		return
	}
	raw := d.complete(schema)
	if raw == nil || string(raw) == "{}" {
		return
	}
	name := learn.SchemaName(e.Methods[0], e.Path)
	for i := 2; schemas[name] != nil; i++ {
		name = fmt.Sprintf("%s-%d", learn.SchemaName(e.Methods[0], e.Path), i)
	}
	if len(raw) > model.MaxSchemaBytes || len(schemas) >= model.MaxSchemas {
		d.note("%s %s: the schema is too large, or one too many, so the content is only searched for attacks", e.Methods[0], e.Path)
		return
	}
	d.size += len(raw)
	schemas[name], e.Body.Schema, e.Body.Base64 = raw, name, d.encoded(schema)
}
