package openapi

// What OpenAPI writes in its own way.

import (
	"regexp"
	"slices"

	"github.com/roobir/f12/internal/model"
)

// pattern keeps an expression that the filter can use. It knows no formats, so the usual ones become expressions.
func (c *converter) pattern(in, out object) {
	if p := text(in, "pattern"); p != "" {
		if _, err := regexp.Compile(p); err != nil {
			c.note("the pattern %.80s uses something that the filter does not know, so it is left out", p)
		} else {
			out["pattern"] = p
			return
		}
	}
	if t := formats[text(in, "format")]; t != "" {
		out["pattern"] = "^(?:" + model.ParameterTypes[t] + ")$"
	}
}

// onlyAnswers takes fields that are read-only out of those that have to be there: that counts for answers, not for requests.
func (c *converter) onlyAnswers(in, out object) {
	required, is := out["required"].([]any)
	if !is {
		return
	}
	fields := map[string]bool{}
	c.readOnly(in, fields, 0)
	left := slices.DeleteFunc(slices.Clone(required), func(x any) bool { name, _ := x.(string); return fields[name] })
	if delete(out, "required"); len(left) > 0 {
		out["required"] = left
	}
}

// onlyAnswersIn does it for parts of one schema, where one part can name a field that another part describes.
func (c *converter) onlyAnswersIn(whole object, parts []any) {
	for _, x := range parts {
		if part, is := x.(object); is {
			c.onlyAnswers(whole, part)
		}
	}
}

// readOnly collects the read-only fields of a schema, also those of the parts that it is made of.
func (d *document) readOnly(v any, out map[string]bool, depth int) {
	m := d.follow(v)
	if m == nil || depth > 5 {
		return
	}
	for name, x := range sub(m, "properties") {
		direct, _ := x.(object) // OpenAPI 3.1 allows it beside a reference
		if yes(direct, "readOnly") || yes(d.follow(x), "readOnly") {
			out[name] = true
		}
	}
	for _, x := range list(m, "allOf") {
		d.readOnly(x, out, depth+1)
	}
}

// limits turns "larger than the minimum" of OpenAPI 3.0 into a number.
func limits(s object) {
	for exclusive, plain := range map[string]string{"exclusiveMinimum": "minimum", "exclusiveMaximum": "maximum"} {
		if on, old := s[exclusive].(bool); old {
			delete(s, exclusive)
			if limit, has := s[plain]; has && on {
				s[exclusive] = limit
				delete(s, plain)
			}
		}
	}
}

func orNull(s object) any {
	if t, is := s["type"].(string); is && s["$ref"] == nil && s["allOf"] == nil && s["anyOf"] == nil && s["oneOf"] == nil && s["const"] == nil {
		s["type"] = []any{t, "null"}
		if values, is := s["enum"].([]any); is && !slices.Contains(values, nil) {
			s["enum"] = append(slices.Clone(values), nil)
		}
		return s
	}
	return object{"anyOf": []any{s, object{"type": "null"}}}
}
