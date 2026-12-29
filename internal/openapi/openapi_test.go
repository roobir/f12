package openapi

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
)

func shop(t *testing.T) *Result {
	t.Helper()
	raw, err := os.ReadFile("testdata/shop.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRead(t *testing.T) {
	r := shop(t)
	at := map[string]model.Endpoint{}
	for _, e := range r.List.Endpoints {
		at[e.Methods[0]+" "+e.Path] = e
	}
	if len(at) != 4 || r.List.Name != "Shop 2" {
		t.Fatalf("%+v", r.List)
	}
	get := at["GET /api/items/{item-id}"]
	if len(get.Parameters) != 4 || get.Parameters[0].Type != model.TypeWhole || get.Parameters[1].Pattern != ".*[a-z]{2}.*" ||
		!get.Parameters[2].Many || len(get.Parameters[2].Values) != 2 || get.Parameters[3].Name != "api_key" || !get.Learning {
		t.Errorf("%+v", get)
	}
	put := at["PUT /api/items/{item-id}"]
	if len(put.Parameters) != 1 || !put.Body.Required || put.Body.Base64[0] != "json.file" || put.Body.Base64[1] != "json.parts.*.file" {
		t.Errorf("%+v %+v", put, put.Body)
	}
	schema := string(r.List.Schemas[put.Body.Schema])
	for _, want := range []string{`"exclusiveMinimum":0`, `"type":["string","null"]`, `#/$defs/Item`, `"maxLength":20`} {
		if !strings.Contains(schema, want) {
			t.Errorf("%s is not in %s", want, schema)
		}
	}
	for _, no := range []string{"example", "The name", "nullable", "(?=", "components"} {
		if strings.Contains(schema, no) {
			t.Errorf("%s is in %s", no, schema)
		}
	}
	photo := at["POST /api/photos"].Body
	if photo.AnyField || photo.Fields[0].Type != model.TypeFile || !photo.Fields[0].Required || *photo.Fields[1].Max != 40 {
		t.Errorf("%+v", photo)
	}
	if far := at["POST /api/far"].Body; far.Schema != "" {
		t.Errorf("%+v has a schema from elsewhere", far)
	}
	if notes := strings.Join(r.Notes, "\n"); !strings.Contains(notes, "evil.example") || !strings.Contains(notes, "(?=x)y") {
		t.Error(notes)
	}
	if problems := (&model.Config{Endpoints: []model.EndpointList{withID(r.List)}}).EndpointProblems(); problems != nil {
		t.Error(problems)
	}
}

func TestReadSwagger2(t *testing.T) {
	r, err := Read([]byte(`{"swagger":"2.0","info":{"title":"Old"},"basePath":"/v1","consumes":["application/json"],
		"definitions":{"U":{"type":"object","properties":{"n":{"type":"string"}}}},
		"paths":{"/u":{"post":{"parameters":[{"in":"body","name":"b","required":true,"schema":{"$ref":"#/definitions/U"}}]}},
		"/f":{"post":{"consumes":["multipart/form-data"],"parameters":[{"in":"formData","name":"x","type":"file"},{"in":"query","name":"ids","type":"array","items":{"type":"integer"}}]}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	f, u := r.List.Endpoints[0], r.List.Endpoints[1]
	if f.Path != "/v1/f" || f.Body.Fields[0].Type != model.TypeFile || f.Parameters[0].Type != model.TypeText || u.Body.Schema == "" || !u.Body.Required {
		t.Errorf("%+v %+v", f, u)
	}
}

func TestRefused(t *testing.T) {
	for name, raw := range map[string]string{"empty": "", "other": `{"a":1}`, "html": "<html>", "no paths": `{"openapi":"3.1.0"}`,
		"aliases": "openapi: 3.0.0\na: &x [1]\nb: [*x, *x]\npaths: {}", "endless": `{"openapi":"3.0.0","paths":{"/a":{"$ref":"#/paths/~1a"}}}`} {
		if _, err := Read([]byte(raw)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// A schema that refers to itself in many places once took minutes.
func TestSchemaWithoutEnd(t *testing.T) {
	for _, format := range []string{"byte", "none"} { // finding many also ends the search
		withoutEnd(t, format)
	}
}

func withoutEnd(t *testing.T, format string) {
	inside := `"file":{"type":"string","format":"` + format + `"}`
	for i := range 30 {
		inside += fmt.Sprintf(`,"a%d":{"$ref":"#/components/schemas/N"}`, i)
	}
	paths := `"/a":{"post":{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/N"}}}}}}`
	start := time.Now()
	out, err := Read([]byte(`{"openapi":"3.0.0","paths":{` + paths + `},"components":{"schemas":{"N":{"type":"object","properties":{` + inside + `}}}}}`))
	if err != nil || time.Since(start) > 5*time.Second {
		t.Fatal(time.Since(start), err)
	}
	if found := out.List.Endpoints[0].Body.Base64; slices.Contains(found, "json.file") != (format == "byte") {
		t.Errorf("%s: found %v", format, found)
	}
}

func TestLargeNumbers(t *testing.T) {
	d := &document{noted: map[string]bool{}}
	p := d.parameter("size", model.InQuery, object{"type": "integer", "enum": []any{float64(1), float64(1000000), nil}}, "x")
	if !slices.Equal(p.Values, []string{"1", "1000000"}) {
		t.Error(p.Values)
	}
}

func FuzzRead(f *testing.F) {
	raw, _ := os.ReadFile("testdata/shop.yaml")
	f.Add(raw)
	f.Add([]byte(`{"openapi":"3.0.0","paths":{"/a":{"get":{"parameters":[{"name":"a","in":"query","schema":{"$ref":"#/x"}}]}}},"x":{"allOf":[{"$ref":"#/x"}]}}`))
	f.Fuzz(func(_ *testing.T, raw []byte) { _, _ = Read(raw) })
}

func TestExpressions(t *testing.T) {
	d := &document{noted: map[string]bool{}}
	for _, c := range []struct{ in, fits, not string }{{"^[a-z]+$", "ab", "a1"}, {"[0-9]", "a1b", "ab"}, {"^a", "ab", "ba"}, {"foo|bar", "xbary", "ba"}, {"^a|b$", "ax", "xa"}, {"^(a|b)$", "b", "ab"}} {
		re := regexp.MustCompile("^(?:" + d.expression(c.in, "x") + ")$")
		if !re.MatchString(c.fits) || re.MatchString(c.not) {
			t.Errorf("%s became %s", c.in, re)
		}
	}
}
