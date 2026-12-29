package openapi

// Fields of forms and of JSON.

import (
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// fields lists the fields of a form.
func (d *document) fields(schema any, where string) (out []model.Parameter, others bool) {
	s := d.follow(schema)
	parts := []object{s}
	for _, x := range list(s, "allOf") {
		parts = append(parts, d.follow(x))
	}
	answers := map[string]bool{}
	d.readOnly(schema, answers, 0)
	for _, s := range parts {
		for _, name := range sorted(sub(s, "properties")) {
			f := d.follow(sub(s, "properties")[name])
			p := d.parameter(name, "", f, where)
			inner := f
			if p.Many {
				inner = d.follow(f["items"])
			}
			if text(inner, "format") == "binary" || text(inner, "contentMediaType") == "application/octet-stream" || text(inner, "type") == "file" {
				p = model.Parameter{Name: name, Type: model.TypeFile, Many: p.Many}
			}
			p.Required = slices.Contains(list(s, "required"), any(name)) && !answers[name]
			out = append(out, p)
		}
		others = others || len(list(s, "anyOf"))+len(list(s, "oneOf")) > 0 || kind(s) == "object" && len(sub(s, "properties")) == 0 && len(list(s, "allOf")) == 0
	}
	return out, others
}

// maxLooks is how many parts of one schema are searched. One that refers to itself has no end.
const maxLooks = 5000

// encoded finds fields of JSON that hold base64. It goes level by level, so the limit only cuts off what is deep inside.
func (d *document) encoded(schema any) (out []string) {
	type place struct {
		schema any
		at     string
		depth  int
	}
	todo := []place{{schema, "json", 0}}
	for looks := 0; len(todo) > 0 && looks < maxLooks && len(out) < 30; looks++ {
		x := todo[0]
		todo = todo[1:]
		s := d.follow(x.schema)
		if s == nil {
			continue
		}
		if x.at != "json" && (text(s, "format") == "byte" || text(s, "contentEncoding") == "base64") && !slices.Contains(out, x.at) {
			out = append(out, x.at)
		}
		if x.depth == 8 || len(todo) > maxLooks {
			continue
		}
		for _, name := range sorted(sub(s, "properties")) {
			todo = append(todo, place{sub(s, "properties")[name], x.at + "." + name, x.depth + 1})
		}
		if items := s["items"]; items != nil {
			todo = append(todo, place{items, x.at + ".*", x.depth + 1})
		}
		for _, k := range schemas {
			for _, one := range list(s, k) {
				todo = append(todo, place{one, x.at, x.depth + 1})
			}
		}
	}
	return out
}

func sorted(m object) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func isJSON(contentType string) bool {
	return strings.HasSuffix(contentType, "/json") || strings.HasSuffix(contentType, "+json")
}
