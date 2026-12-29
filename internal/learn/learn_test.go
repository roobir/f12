package learn

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf"
	"github.com/roobir/f12/internal/waf/attack"
)

type request struct{ client, method, path, kind, body string }

// seen sends requests through the real filter, and returns what it told.
func seen(t *testing.T, requests []request) []attack.Event {
	t.Helper()
	dir := os.Getenv("F12_RULES")
	if dir == "" {
		t.Skip("F12_RULES is not set")
	}
	r, err := rulepack.Open(rulepack.Ref{Version: "4.25.3"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	short, err := os.MkdirTemp("", "f12") // the name of a socket cannot be long
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(short) })
	socket, events := filepath.Join(short, "s"), make(chan attack.Event, 100)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = attack.Listen(ctx, socket, func(e attack.Event) { events <- e }) }()
	s := model.Site{ID: "s", Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: model.WAFBlock, RecordFrom: []string{"192.0.2.0/24"}}}
	w, err := waf.Load(s, model.DefaultWAFProfile, waf.Filter{Rules: r, Socket: socket})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range requests {
		tx := w.NewTransaction()
		tx.ProcessConnection(q.client, 1, "127.0.0.1", 443)
		tx.ProcessURI(q.path, q.method, "HTTP/1.1")
		tx.AddRequestHeader("Host", "x.test")
		tx.AddRequestHeader("User-Agent", "Mozilla/5.0")
		tx.AddRequestHeader("Accept", "*/*")
		if q.kind != "" {
			tx.AddRequestHeader("Content-Type", q.kind)
			tx.AddRequestHeader("Content-Length", strconv.Itoa(len(q.body)))
		}
		if tx.ProcessRequestHeaders() == nil {
			_, _, _ = tx.WriteRequestBody([]byte(q.body))
			_, _ = tx.ProcessRequestBody()
		}
		tx.ProcessLogging()
		_ = tx.Close()
	}
	var out []attack.Event
	for {
		select {
		case e := <-events:
			out = append(out, e)
		case <-time.After(700 * time.Millisecond):
			return out
		}
	}
}

func TestLearning(t *testing.T) {
	const in, js = "192.0.2.7", "application/json"
	events := seen(t, []request{
		{in, "GET", "/users/12?page=2&token=abc&day=2026-01-02", "", ""},
		{in, "GET", "/users/13?page=30&token=x", "", ""},
		{in, "POST", "/users", js, `{"name":"Secret Name","age":31,"tags":["a","b"],"home":{"city":"Bonn"},"ok":true,"none":null,"file":"aGVsbG8gd29ybGQgdGhpcyBpcyB0ZXh0"}`},
		{in, "POST", "/login", "application/x-www-form-urlencoded", "email=ann%40example.com&password=hunter22"},
		{in, "GET", "/static/app.css", "", ""},
		{"198.51.100.1", "GET", "/stranger?a=1", "", ""},
		{in, "GET", "/search?q=%3Cscript%3Ealert(1)%3C/script%3E", "", ""},
	})
	for _, e := range events {
		for _, r := range e.Rules {
			if attack.IsShapeRule(r.ID) && (strings.Contains(r.Value, "Secret") || strings.Contains(r.Value, "hunter") || strings.Contains(r.Value, "Bonn")) {
				t.Errorf("a value left the filter: %+v", r)
			}
		}
	}
	file := filepath.Join(t.TempDir(), "learned.json")
	r := Open(file)
	left, keep := r.Sort(events)
	keep()
	if len(left) != 1 || left[0].Path != "/search" || slices.ContainsFunc(left[0].Rules, func(x attack.Rule) bool { return attack.IsShapeRule(x.ID) }) {
		t.Errorf("attacks: %+v", left)
	}
	if err := r.Save(); err != nil {
		t.Fatal(err)
	}
	out := Suggest(Open(file).Pages("s"), nil)
	at := map[string]Suggestion{}
	for _, s := range out {
		at[s.Endpoint.Methods[0]+" "+s.Endpoint.Path] = s
	}
	if len(at) != 4 {
		t.Fatalf("%+v", at)
	}
	users := at["GET /users/{id}"]
	types := map[string]string{}
	for _, p := range users.Endpoint.Parameters {
		types[p.Name] = p.Type
	}
	if users.Requests != 2 || types["id"] != model.TypeWhole || types["page"] != model.TypeWhole || types["token"] != model.TypeText || types["day"] != model.TypeDate {
		t.Errorf("%+v", users)
	}
	if s := string(at["POST /users"].Schema); !strings.Contains(s, `"city"`) || !strings.Contains(s, `"boolean"`) || !strings.Contains(s, `"array"`) {
		t.Errorf("schema %s", s)
	}
	if b := at["POST /users"].Endpoint.Body.Base64; len(b) != 1 || b[0] != "json.file" {
		t.Errorf("base64: %v", b)
	}
	if login := at["POST /login"].Endpoint.Body; login == nil || len(login.Fields) != 2 || login.Fields[0].Type != model.TypeEmail {
		t.Errorf("%+v", login)
	}
	if at["GET /static/*"].Requests != 1 {
		t.Errorf("%+v", at)
	}
	// Once they are in the list, nothing is left to suggest.
	list := &model.EndpointList{}
	for _, s := range out {
		list.Endpoints = append(list.Endpoints, s.Endpoint)
	}
	if again := Suggest(r.Pages("s"), list); len(again) != 0 {
		t.Errorf("suggested again: %+v", again)
	}
	list.Endpoints = slices.DeleteFunc(list.Endpoints, func(e model.Endpoint) bool { return e.Path == "/login" })
	for i := range list.Endpoints {
		list.Endpoints[i].Parameters = slices.DeleteFunc(slices.Clone(list.Endpoints[i].Parameters), func(p model.Parameter) bool { return p.Name == "day" })
	}
	if again := Suggest(r.Pages("s"), list); len(again) != 2 || again[1].Replaces != "/users/{id}" {
		t.Errorf("%+v", again)
	}
}
