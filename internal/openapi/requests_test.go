package openapi

import (
	"strings"
	"testing"
)

// one reads a description of a single operation.
func one(t *testing.T, version, operation, more string) *Result {
	t.Helper()
	r, err := Read([]byte(`{` + version + `,"paths":{"/a":{"post":` + operation + `}}` + more + `}`))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

const v3 = `"openapi":"3.0.0"`

// A server fills in read-only fields itself, so nobody can demand them.
func TestReadOnly(t *testing.T) {
	const parts = `,"components":{"schemas":{"ID":{"type":"object","properties":{"id":{"type":"integer","readOnly":true}}},
		"User":{"type":"object","required":["id","name"],"properties":{"id":{"type":"integer","readOnly":true},"name":{"type":"string"}}},
		"Both":{"allOf":[{"$ref":"#/components/schemas/ID"},{"required":["id","age"],"properties":{"age":{"type":"integer"}}}]}}}`
	for name, left := range map[string]string{"User": `"required":["name"]`, "Both": `"required":["age"]`} {
		r := one(t, v3, `{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/`+name+`"}}}}}`, parts)
		raw := string(r.List.Schemas[r.List.Endpoints[0].Body.Schema])
		if !strings.Contains(raw, left) || strings.Contains(raw, `"required":["id"`) {
			t.Errorf("%s: %s", name, raw)
		}
	}
	r := one(t, v3, `{"requestBody":{"content":{"application/x-www-form-urlencoded":{"schema":{"$ref":"#/components/schemas/User"}}}}}`, parts)
	if f := r.List.Endpoints[0].Body.Fields; len(f) != 2 || f[0].Required || !f[1].Required {
		t.Errorf("%+v", f)
	}
}

func TestSeveralKindsOfJSON(t *testing.T) {
	const list, object = `{"schema":{"type":"array"}}`, `{"schema":{"type":"object"}}`
	for content, want := range map[string]string{
		`"application/json-patch+json":` + list + `,"application/merge-patch+json":` + object: `{"anyOf":[{"type":"array"},{"type":"object"}]}`,
		`"application/json":` + list + `,"application/x+json":` + list:                        `{"type":"array"}`,
		`"application/json":` + list + `,"application/x+json":{}`:                             ``,
	} {
		r := one(t, v3, `{"requestBody":{"content":{`+content+`}}}`, "")
		if got := string(r.List.Schemas[r.List.Endpoints[0].Body.Schema]); got != want {
			t.Errorf("%s became %s", content, got)
		}
	}
}

func TestListsInOldForms(t *testing.T) {
	for format, many := range map[string]bool{"": false, `,"collectionFormat":"csv"`: false, `,"collectionFormat":"multi"`: true} {
		r := one(t, `"swagger":"2.0"`, `{"parameters":[{"name":"ids","in":"formData","type":"array","items":{"type":"integer"}`+format+`}]}`, "")
		if f := r.List.Endpoints[0].Body.Fields; len(f) != 1 || f[0].Many != many || (f[0].Type == "whole") != many {
			t.Errorf("%q: %+v", format, f)
		}
	}
}
