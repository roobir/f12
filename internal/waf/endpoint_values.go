package waf

// What a parameter may contain.

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// expression is what the whole value has to match, without the ends; empty if it can be anything.
func expression(p model.Parameter) string {
	if len(p.Values) > 0 {
		out := make([]string, len(p.Values))
		for i, v := range p.Values {
			out[i] = regexp.QuoteMeta(v)
		}
		return strings.Join(out, "|")
	}
	if p.Pattern != "" {
		return "(?-s:" + p.Pattern + ")" // the engine lets a dot stand for the end of a line, which nobody expects
	}
	return model.ParameterTypes[p.Type]
}

func (b *builder) value(phase int, where string, p model.Parameter) {
	if p.Required {
		missing := []string{fmt.Sprintf(`&%s "@eq 0"`, where)}
		if p.In == "" {
			missing = append([]string{sentForm}, missing...) // JSON at the same address has other fields
		}
		b.refuse(phase, p.Name+" is missing", missing...)
	}
	if !p.Many && p.In != model.InHeader { // two values, of which the app may read another one than the filter
		b.refuse(phase, p.Name+" is there more than once", fmt.Sprintf(`&%s "@gt 1"`, where))
	}
	if x := expression(p); x != "" {
		if !p.Required { // an empty field of a form is as good as none
			x += "|"
		}
		b.refuse(phase, p.Name+" has another form", fmt.Sprintf(`%s "!@rx ^(?:%s)$"`, where, x))
	}
	b.limits(phase, where, p)
	if p.Type == model.TypeBase64 {
		b.quiet(phase, fmt.Sprintf(`SecRule %s "@rx ^.+$"`, where), decode)
	}
}

func (b *builder) limits(phase int, where string, p model.Parameter) {
	if p.Type == model.TypeWhole {
		if p.Min != nil || p.Max != nil { // the engine takes a number that is too long for it as 0
			b.refuse(phase, p.Name+" is too large", where+` "@rx ^[-+]?[0-9]{19}"`)
		}
		for _, l := range []struct {
			limit          *int64
			operator, text string
		}{{p.Min, "@lt", "too small"}, {p.Max, "@gt", "too large"}} {
			if l.limit != nil {
				b.refuse(phase, p.Name+" is "+l.text, where+` "@rx ^[-+]?[0-9]+$"`, fmt.Sprintf(`MATCHED_VARS "%s %d"`, l.operator, *l.limit))
			}
		}
		return
	}
	// The filter counts bytes, and a letter can have up to four.
	if p.Min != nil && *p.Min > 0 {
		some := "."
		if p.Required {
			some = "^"
		}
		b.refuse(phase, p.Name+" is too short", where+` "@rx `+some+`"`, fmt.Sprintf(`MATCHED_VARS "@lt %d"`, *p.Min)+byLength)
	}
	if p.Max != nil {
		b.refuse(phase, p.Name+" is too long", where+` "@rx ^[\x00-\x7f]*$"`, fmt.Sprintf(`MATCHED_VARS "@gt %d"`, *p.Max)+byLength)
		b.refuse(phase, p.Name+" is too long", fmt.Sprintf(`%s "@gt %d"`, where, *p.Max*4)+byLength)
	}
}
