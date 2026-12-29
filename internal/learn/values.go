package learn

// Parameters from values of which only the kind is known.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// Field is one parameter or field, over all requests.
type Field struct {
	In       string   `json:"in,omitempty"`
	Name     string   `json:"name"`
	File     bool     `json:"file,omitempty"`
	Length   int      `json:"length"`
	Kinds    []string `json:"kinds,omitempty"` // that all values had
	Requests int      `json:"requests"`
	Some     bool     `json:"some,omitempty"` // one of them had a value
}

func (p *Page) field(v Value) {
	key := v.In + ":" + v.Name
	f := p.Fields[key]
	if f == nil {
		if len(p.Fields) >= maxFields {
			p.Unnamed.add(Unnamed{Query: v.In != "", Body: v.In == ""})
			return
		}
		f = &Field{In: v.In, Name: v.Name, File: v.File}
		p.Fields[key] = f
	}
	f.Requests++
	f.Length = max(f.Length, v.Length)
	if v.Length == 0 {
		return // an empty value fits every type
	}
	if !f.Some {
		f.Some, f.Kinds = true, v.Kinds
		return
	}
	f.Kinds = slices.DeleteFunc(slices.Clone(f.Kinds), func(k string) bool { return !slices.Contains(v.Kinds, k) })
}

// named gives the varying parts of an address different names and types.
func named(path string) (string, []model.Parameter) {
	var out []model.Parameter
	parts, used := strings.Split(path, "/"), map[string]int{}
	for i, p := range parts {
		if !strings.HasPrefix(p, "{") {
			continue
		}
		name, kind := map[string]string{aNumber: "id", aUUID: "uuid", aToken: "token", aName: "name"}[p], model.TypeText
		switch p {
		case aNumber:
			kind = model.TypeWhole
		case aUUID:
			kind = model.TypeUUID
		}
		if used[name]++; used[name] > 1 {
			name += fmt.Sprint(used[name])
		}
		parts[i] = "{" + name + "}"
		if kind != model.TypeText {
			out = append(out, model.Parameter{Name: name, In: model.InPath, Type: kind})
		}
	}
	return strings.Join(parts, "/"), out
}

// enough is how often a page has to be seen before a parameter that was always there counts as required.
const enough = 20

func (f *Field) parameter(requests int) model.Parameter {
	p := model.Parameter{Name: f.Name, In: f.In, Type: f.typed(), Required: requests >= enough && f.Requests >= requests}
	if f.File {
		p.Type = model.TypeFile
	}
	if p.Type == model.TypeText {
		p.Max = f.longest()
	}
	return p
}

// typed takes the kind that says the most. 0 and 1 are more often numbers than answers.
func (f *Field) typed() string {
	for _, t := range []string{model.TypeUUID, model.TypeTime, model.TypeDate, model.TypeEmail, model.TypeWhole, model.TypeNumber, model.TypeYesNo, model.TypeBase64} {
		if slices.Contains(f.Kinds, t) {
			return t
		}
	}
	return model.TypeText
}

// longest is a limit with much space above what was seen, or nil.
func (f *Field) longest() *int64 {
	for _, n := range []int64{64, 256, 1024, 4096, 16384} {
		if int64(f.Length)*2 <= n {
			return &n
		}
	}
	return nil
}
