package waf

// Forms that an endpoint takes.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// sentForm holds when the content is a form, and not JSON with that word somewhere.
const sentForm = `REQUEST_HEADERS:Content-Type "@rx (?i)^[^;]*form[^;+]*(?:;|$)"`

func isForm(types []string) bool {
	return slices.ContainsFunc(types, func(t string) bool { return strings.Contains(t, "form") || strings.Contains(t, "*") })
}

func (b *builder) form(x *model.Body) {
	names, files := []string{}, []string{}
	for _, f := range x.Fields {
		if f.Type == model.TypeFile {
			files = append(files, regexp.QuoteMeta(f.Name))
			if f.Required {
				b.refuse(2, "The file "+f.Name+" is missing", sentForm, fmt.Sprintf(`&FILES:%s "@eq 0"`, f.Name))
			}
			continue
		}
		names = append(names, regexp.QuoteMeta(f.Name))
		b.value(2, "ARGS_POST:"+f.Name, f)
	}
	if !x.AnyField {
		b.refuse(2, "The form has no such field", sentForm, fmt.Sprintf(`ARGS_POST_NAMES "!@rx ^(?:%s)$"`, strings.Join(append(names, `\b\B`), "|")))
		b.refuse(2, "The form has no such file", sentForm, fmt.Sprintf(`FILES_NAMES "!@rx ^(?:%s)$"`, strings.Join(append(files, `\b\B`), "|")))
	}
}
