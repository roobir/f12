package openapi

// Schemas. OpenAPI 3.0 and Swagger 2 have a dialect of their own; the filter wants JSON Schema 2020-12, complete in itself.

import (
	"encoding/json"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// What a schema can have, by what stands in it. Everything else is for readers only.
var (
	plainKeys = []string{"type", "const", "enum", "multipleOf", "maximum", "minimum", "exclusiveMaximum", "exclusiveMinimum", "maxLength", "minLength", "maxItems", "minItems",
		"uniqueItems", "maxContains", "minContains", "maxProperties", "minProperties", "required", "dependentRequired"}
	oneSchema = []string{"items", "additionalProperties", "not", "contains", "propertyNames", "if", "then", "else", "unevaluatedProperties", "unevaluatedItems"}
	schemas   = []string{"allOf", "anyOf", "oneOf", "prefixItems"}
	byName    = []string{"properties", "patternProperties", "dependentSchemas"}
	formats   = map[string]string{"uuid": model.TypeUUID, "date": model.TypeDate, "date-time": model.TypeTime, "email": model.TypeEmail}
	notInName = regexp.MustCompile(`[^A-Za-z0-9_.-]`)
)

// converter rewrites one schema and collects the others that it needs.
type converter struct {
	*document
	needed map[string]string // name here, by reference
	todo   []string
}

// complete returns a schema with everything it refers to.
func (d *document) complete(schema any) json.RawMessage {
	c := &converter{document: d, needed: map[string]string{}}
	out, _ := c.schema(schema).(object)
	if out == nil {
		return nil
	}
	defs := object{}
	for len(c.todo) > 0 {
		ref := c.todo[0]
		c.todo = c.todo[1:]
		defs[c.needed[ref]] = c.schema(d.find(ref))
	}
	if len(defs) > 0 {
		out["$defs"] = defs
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return nil // cannot happen, it came from JSON
	}
	return raw
}

func (c *converter) schema(v any) any {
	m, is := v.(object)
	if !is {
		if b, is := v.(bool); is {
			return b
		}
		return true
	}
	out := object{}
	if ref := text(m, "$ref"); ref != "" {
		if !strings.HasPrefix(ref, "#/") || c.find(ref) == nil {
			c.note("%s is not in this file, so anything is possible there", ref)
			return true
		}
		out["$ref"] = "#/$defs/" + c.name(ref)
	}
	for _, k := range plainKeys {
		if x, has := m[k]; has {
			out[k] = x
		}
	}
	for _, k := range oneSchema {
		if x, has := m[k]; has {
			if items, tuple := x.([]any); tuple && k == "items" {
				out["prefixItems"] = c.all(items)
				continue
			}
			out[k] = c.schema(x)
		}
	}
	for _, k := range schemas {
		if x, is := m[k].([]any); is && len(x) > 0 {
			out[k] = c.all(x)
			if k == "allOf" {
				c.onlyAnswersIn(m, out[k].([]any))
			}
		}
	}
	for _, k := range byName {
		if x, is := m[k].(object); is {
			named := object{}
			for name, s := range x {
				named[name] = c.schema(s)
			}
			out[k] = named
		}
	}
	c.onlyAnswers(m, out)
	c.pattern(m, out)
	limits(out)
	if yes(m, "nullable") {
		return orNull(out)
	}
	return out
}

func (c *converter) all(list []any) []any {
	out := make([]any, len(list))
	for i, x := range list {
		out[i] = c.schema(x)
	}
	return out
}

func (c *converter) name(ref string) string {
	if have := c.needed[ref]; have != "" {
		return have
	}
	last := ref[strings.LastIndexByte(ref, '/')+1:]
	if x, err := url.PathUnescape(last); err == nil {
		last = x
	}
	name := notInName.ReplaceAllString(last, "_")
	for slices.Contains(slices.Collect(maps.Values(c.needed)), name) {
		name += "_"
	}
	c.needed[ref] = name
	c.todo = append(c.todo, ref)
	return name
}
