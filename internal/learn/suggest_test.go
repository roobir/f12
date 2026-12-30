package learn

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/attack"
)

// after returns what is suggested after these requests: a method, an address, the size with the type, and what the filter wrote.
func after(t *testing.T, list *model.EndpointList, requests ...[4]string) []Suggestion {
	t.Helper()
	r := Open(t.TempDir() + "/x")
	events := []attack.Event{}
	for _, q := range requests {
		events = append(events, attack.Event{Site: "s", Method: q[0], Path: q[1], Rules: []attack.Rule{{ID: attack.FirstShape, Message: q[2], Value: ";" + q[3]}}})
	}
	others, keep := r.Sort(events)
	if len(others) != 0 || len(r.Pages("s")) != 0 {
		t.Error("something was kept too early")
	}
	keep()
	out := Suggest(r.Pages("s"), list)
	check := model.EndpointList{ID: "x", Name: "x", Schemas: map[string]json.RawMessage{}}
	for _, s := range out {
		check.Endpoints = append(check.Endpoints, s.Endpoint)
		if s.Endpoint.Body != nil && s.Endpoint.Body.Schema != "" {
			check.Schemas[s.Endpoint.Body.Schema] = json.RawMessage(`{}`)
		}
	}
	if p := (&model.Config{Endpoints: []model.EndpointList{check}}).EndpointProblems(); len(p) > 0 {
		t.Errorf("this cannot be saved: %v", p)
	}
	return out
}

const js = " application/json"

func TestOwnRulesAreAttacks(t *testing.T) {
	r := Open(t.TempDir() + "/x")
	others, keep := r.Sort([]attack.Event{{Site: "s", Method: "GET", Path: "/a", Rules: []attack.Rule{{ID: attack.FirstShape, Message: " ", Value: ";"}, {ID: 200034, Message: "x"}}}})
	if keep(); len(others) != 1 || len(r.Pages("s")) != 0 {
		t.Errorf("%+v, and learned %+v", others, r.Pages("s"))
	}
}

func TestOneAddress(t *testing.T) {
	out := after(t, nil, [4]string{"GET", "/orders/12", " ", ""}, [4]string{"GET", "/orders/a1b2c3d4e5f6a7b8c9", " ", ""}, [4]string{"GET", "/shops/3/orders/1", " ", ""})
	if len(out) != 2 || out[0].Endpoint.Path != "/orders/{name}" || len(out[0].Endpoint.Parameters) != 0 || len(out[1].Endpoint.Parameters) != 2 {
		t.Errorf("%+v", out)
	}
	number := []model.Parameter{{Name: "id", In: model.InPath, Type: model.TypeWhole}}
	list := &model.EndpointList{Endpoints: []model.Endpoint{{Path: "/orders/{id}", Methods: []string{"GET"}, Parameters: number}}}
	out = after(t, list, [4]string{"GET", "/orders/a1b2c3d4e5f6a7b8c9", " ", ""})
	if len(out) != 1 || out[0].Replaces != "/orders/{id}" || len(out[0].Endpoint.Parameters) != 0 {
		t.Errorf("%+v", out)
	}
}

func TestSeveralPagesOfOneEndpoint(t *testing.T) {
	list := &model.EndpointList{Endpoints: []model.Endpoint{{Path: "/users/*", Methods: []string{"GET"}}, {Path: "/blog", Methods: []string{"GET"}}}}
	out := after(t, list, [4]string{"GET", "/users/list", " ", "ARGS_GET:page~1;"}, [4]string{"GET", "/users/find", " ", "ARGS_GET:q~3;"}, [4]string{"GET", "/blog/style.css", " ", ""})
	if len(out) != 2 || out[0].Endpoint.Path != "/blog/*" || out[1].Replaces != "/users/*" || len(out[1].Endpoint.Parameters) != 2 || out[1].Requests != 2 {
		t.Errorf("%+v", out)
	}
	if len(list.Endpoints[0].Parameters) != 0 {
		t.Error("the list itself changed")
	}
}

func TestWhatHasNoName(t *testing.T) {
	out := after(t, nil, [4]string{"POST", "/a", "40" + js, "ARGS_GET:a b~1;ARGS_POST:json.first name~3;ARGS_POST:json.age~2;ARGS_POST:json.age~w;"},
		[4]string{"POST", "/b", "40" + js, "ARGS_POST:json.stock.12~1;"}, [4]string{"POST", "/c", "2000" + js, strings.Repeat("ARGS_POST:json.x~1;", 90)[:1600]},
		[4]string{"POST", "/d", js, "ARGS_POST:json.list.0.a~1;ARGS_POST:json.list.1.a~1;"})
	if len(out) != 4 {
		t.Fatalf("%+v", out)
	}
	if e := out[0].Endpoint; !e.AnyParameter || !e.Body.AnyField || strings.Contains(string(out[0].Schema), "additionalProperties") {
		t.Errorf("%+v %s", e, out[0].Schema)
	}
	if s := string(out[1].Schema); !strings.Contains(s, `"stock":{}`) {
		t.Errorf("a number as a name became %s", s)
	}
	if out[2].Endpoint.AnyParameter || strings.Contains(string(out[2].Schema), "additionalProperties") {
		t.Errorf("only half was read: %+v %s", out[2].Endpoint, out[2].Schema)
	}
	if s := string(out[3].Schema); !strings.Contains(s, `"items":{`) || !strings.Contains(s, `"additionalProperties":false`) || out[3].Endpoint.Body.MaxKB != 0 || out[0].Endpoint.Body.MaxKB != 16 {
		t.Errorf("%+v %s", out[3].Endpoint.Body, s)
	}
}

func TestWiderSchema(t *testing.T) {
	first := [4]string{"POST", "/orders", "100" + js, "ARGS_POST:json.item~3;ARGS_POST:json.count~1;ARGS_POST:json.lines.0.a~1;ARGS_POST:json.count~w;"}
	one := after(t, nil, first)[0]
	list := &model.EndpointList{Endpoints: []model.Endpoint{one.Endpoint}, Schemas: map[string]json.RawMessage{one.Endpoint.Body.Schema: one.Schema}}
	if again := after(t, list, first); len(again) != 0 {
		t.Errorf("suggested again: %+v", again)
	}
	more := [4]string{"POST", "/orders", "90000" + js, "ARGS_POST:json.item~900;ARGS_POST:json.count~3;ARGS_POST:json.note~4;ARGS_POST:json.to.city~4;ARGS_POST:json.to.zip~4;ARGS_POST:json.lines.0.b~1;"}
	out := after(t, list, first, more)
	if len(out) != 1 || out[0].Endpoint.Body.MaxKB != 1024 {
		t.Fatalf("%+v", out)
	}
	var s struct {
		Properties map[string]struct {
			Properties map[string]any
			Items      struct{ Properties map[string]any }
			MaxLength  int
			Pattern    string
		}
	}
	if err := json.Unmarshal(out[0].Schema, &s); err != nil {
		t.Fatal(err)
	}
	p := s.Properties
	if len(p) != 5 || p["item"].MaxLength < 900 || p["count"].Pattern != "" || len(p["to"].Properties) != 2 || len(p["lines"].Items.Properties) != 2 {
		t.Errorf("%s", out[0].Schema)
	}
	list.Schemas[one.Endpoint.Body.Schema], list.Endpoints[0] = out[0].Schema, out[0].Endpoint
	if again := after(t, list, first, more); len(again) != 0 {
		t.Errorf("suggested again: %+v", again)
	}
	// Behind a reference it works too, and a schema with choices stays as it is.
	list.Schemas[one.Endpoint.Body.Schema] = json.RawMessage(`{"$ref":"#/$defs/a","$defs":{"a":{"properties":{"item":{}},"additionalProperties":false}}}`)
	if out := after(t, list, more); len(out) != 1 || !strings.Contains(string(out[0].Schema), `"note"`) {
		t.Errorf("%+v", out)
	}
	list.Schemas[one.Endpoint.Body.Schema] = json.RawMessage(`{"anyOf":[{"properties":{},"additionalProperties":false},{"type":"array"}]}`)
	if out := after(t, list, more); len(out) != 0 {
		t.Errorf("%+v", out)
	}
	if !slices.Equal(one.Endpoint.Methods, []string{"POST"}) {
		t.Error("the suggestion changed")
	}
}

func TestTrackingIsNoPartOfTheApp(t *testing.T) {
	visit := [4]string{"GET", "/a", " ", "ARGS_GET:q~3;ARGS_GET:utm_source~4;ARGS_GET:fbclid~9;"}
	for _, list := range []*model.EndpointList{nil, {Tracking: true}, {}} {
		want := 1
		if list != nil && !list.Tracking {
			want = 3
		}
		if out := after(t, list, visit); len(out) != 1 || len(out[0].Endpoint.Parameters) != want {
			t.Errorf("%+v", out)
		}
	}
}
