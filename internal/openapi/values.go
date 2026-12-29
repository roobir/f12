package openapi

// Parameters, fields of forms, and fields in base64.

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// kind returns the type of a schema, without null.
func kind(s object) string {
	if t := text(s, "type"); t != "" {
		return t
	}
	for _, t := range list(s, "type") {
		if t, _ := t.(string); t != "" && t != "null" {
			return t
		}
	}
	return ""
}

// parameter describes one value. s is its schema; in Swagger 2 that is the parameter itself.
func (d *document) parameter(name, in string, s object, where string) model.Parameter {
	p := model.Parameter{Name: name, In: in, Type: model.TypeText}
	if kind(s) == "array" {
		p.Many = true
		s = d.follow(s["items"])
	}
	format := text(s, "format")
	switch kind(s) {
	case "integer":
		p.Type = model.TypeWhole
		p.Min, p.Max = whole(s, "minimum"), whole(s, "maximum")
	case "number":
		p.Type = model.TypeNumber
	case "boolean":
		p.Type = model.TypeYesNo
	default:
		p.Min, p.Max = whole(s, "minLength"), whole(s, "maxLength")
		if t := formats[format]; t != "" {
			p.Type, p.Min, p.Max = t, nil, nil
		} else if format == "byte" || text(s, "contentEncoding") == "base64" {
			p.Type = model.TypeBase64
		}
	}
	for _, v := range list(s, "enum") {
		if n, is := v.(float64); is {
			p.Values = append(p.Values, strconv.FormatFloat(n, 'f', -1, 64)) // not 1e+06
		} else if v != nil {
			p.Values = append(p.Values, fmt.Sprint(v))
		}
	}
	if e := text(s, "pattern"); e != "" {
		p.Pattern = d.expression(e, where+", "+name)
	}
	if in == model.InPath {
		p.Min, p.Max = nil, nil
	}
	if p.Type != model.TypeWhole { // a length
		for _, limit := range []**int64{&p.Min, &p.Max} {
			if *limit != nil && (**limit < 0 || **limit >= 1<<30) {
				*limit = nil
			}
		}
	}
	if len(p.Values) > 100 || slices.ContainsFunc(p.Values, func(v string) bool {
		return len(v) > 200 || strings.ContainsAny(v, "\"\x00\r\n") || strings.Contains(v, "%{")
	}) {
		p.Values = nil
		d.note("%s, %s: the list of values is too long or has special characters, so any value is possible", where, name)
	}
	return p
}

func whole(s object, key string) *int64 {
	f, is := s[key].(float64)
	if !is || f != float64(int64(f)) {
		return nil
	}
	n := int64(f)
	return &n
}

// expression makes one that matches the whole value. In OpenAPI, one without ends can match a part of it.
func (d *document) expression(e, where string) string {
	switch {
	case strings.Contains(e, "|"): // its ends can belong to one of the alternatives
		e = ".*(?:" + e + ").*"
	case !strings.HasPrefix(e, "^"):
		e = ".*" + e
	}
	if !strings.HasSuffix(e, ".*") && (!strings.HasSuffix(e, "$") || strings.HasSuffix(e, `\$`)) {
		e += ".*"
	}
	if _, err := regexp.Compile(e); err != nil || len(e) > 500 || strings.ContainsAny(e, "\"\r\n") || strings.Contains(e, "%{") {
		d.note("%s: the filter cannot use the pattern, so it is left out", where)
		return ""
	}
	return e
}
