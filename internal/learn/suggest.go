package learn

// From what was seen to endpoints that somebody can take over.

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// Suggestion is an endpoint that is missing in the list of a site, or that lacks something there.
type Suggestion struct {
	Endpoint model.Endpoint  `json:"endpoint"`
	Schema   json.RawMessage `json:"schema,omitempty"` // of its body; Endpoint.Body.Schema has the name for it
	// Replaces is the path of the endpoint in the list that would become this one.
	Replaces string `json:"replaces,omitempty"`
	Requests int    `json:"requests"`
	Last     int64  `json:"last"`
}

// alike is how many addresses that differ in one part only become one endpoint.
const alike = 8

// Suggest compares what was seen with a list, which may be nil.
func Suggest(pages []Page, list *model.EndpointList) []Suggestion {
	out, more := []Suggestion{}, map[int]*Suggestion{} // by number in the list, because many pages can belong to one endpoint
	for _, p := range together(pages) {
		e, schema := p.endpoint()
		if list == nil || list.Tracking {
			e.Parameters = slices.DeleteFunc(e.Parameters, forTracking)
		}
		i, fits := covering(list, e)
		if i < 0 {
			out = append(out, Suggestion{Endpoint: e, Schema: schema, Requests: p.Requests, Last: p.Last})
			continue
		}
		s := more[i]
		if s == nil {
			s = &Suggestion{Endpoint: list.Endpoints[i], Replaces: list.Endpoints[i].Path}
		}
		if s.extend(&p, e, list, fits) {
			s.Requests, s.Last, more[i] = s.Requests+p.Requests, max(s.Last, p.Last), s
		}
	}
	for _, s := range more {
		out = append(out, *s)
	}
	slices.SortFunc(out, func(a, b Suggestion) int {
		return cmp.Or(cmp.Compare(a.Endpoint.Path, b.Endpoint.Path), slices.Compare(a.Endpoint.Methods, b.Endpoint.Methods))
	})
	return out
}

var trackingName = regexp.MustCompile(`^(?:` + model.TrackingParameters + `)$`)

func forTracking(p model.Parameter) bool {
	return p.In == model.InQuery && trackingName.MatchString(p.Name)
}

func (p *Page) endpoint() (model.Endpoint, json.RawMessage) {
	e := model.Endpoint{Methods: []string{p.Method}, Learning: true}
	var schema json.RawMessage
	e.Path, e.Parameters = named(p.Path)
	fields, inJSON := []model.Parameter{}, []*Field{}
	for _, key := range sortedKeys(p.Fields) {
		f := p.Fields[key]
		switch {
		case f.In == model.InQuery:
			e.Parameters = append(e.Parameters, f.parameter(p.Requests))
		case strings.HasPrefix(f.Name, "json."):
			inJSON = append(inJSON, f)
		case f.Name != "json":
			fields = append(fields, f.parameter(p.Requests))
		}
	}
	e.AnyParameter = p.Unnamed.Query
	if len(e.Parameters) > model.MaxParameters {
		e.Parameters, e.AnyParameter = e.Parameters[:model.MaxParameters], true
	}
	if len(p.Types) == 0 {
		return e, nil
	}
	e.Body = &model.Body{Types: slices.Sorted(slices.Values(p.Types)), AnyField: p.Unnamed.Body}
	if !p.Unsized {
		e.Body.MaxKB = roomFor(p.Bytes)
	}
	if len(fields) > model.MaxParameters {
		fields, e.Body.AnyField = fields[:model.MaxParameters], true
	}
	e.Body.Fields = fields
	if len(inJSON) > 0 {
		schema = schemaOf(inJSON, p.Requests, p.Unnamed.Body)
		e.Body.Schema = SchemaName(p.Method, e.Path)
		for _, f := range inJSON {
			if f.typed() == model.TypeBase64 && len(e.Body.Base64) < 30 {
				e.Body.Base64 = append(e.Body.Base64, strings.ReplaceAll(f.Name, aKey, anIndex))
			}
		}
	}
	return e, schema
}

func sortedKeys(m map[string]*Field) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// SchemaName makes a name for the schema of an endpoint, such as post-users-id.
func SchemaName(method, path string) string {
	name := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}, strings.ToLower(method)+path)
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	return strings.Trim(name[:min(len(name), 120)], "-")
}

// roomFor is a limit with much space above what was seen, in KB.
func roomFor(seen int64) int {
	for _, kb := range []int{16, 128, 1024, 10 << 10, 100 << 10, 1 << 20} {
		if seen*4 <= int64(kb)<<10 {
			return kb
		}
	}
	return 0
}
