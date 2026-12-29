package learn

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/attack"
)

func TestAddresses(t *testing.T) {
	for in, want := range map[string]string{"/": "/", "/a/12/b": "/a/{number}/b", "/a/123e4567-e89b-12d3-a456-426614174000": "/a/{uuid}", "/reset/9f8e7d6c5b4a39281706": "/reset/{token}",
		"/x/y.JS": "/x/*", "/favicon.ico": "/favicon.ico", "/a/": "/a", "/a/b c": "/a/{name}", "*": "", "/very…": ""} {
		if got := general(in); got != want {
			t.Errorf("%s became %q", in, got)
		}
	}
	var pages []Page
	for _, name := range []string{"ann", "bob", "cid", "dan", "eve", "fay", "gus", "hal"} {
		pages = append(pages, Page{Path: "/people/" + name + "/photo", Method: "GET", Requests: 1})
	}
	if s := Suggest(pages, nil); len(s) != 1 || s[0].Endpoint.Path != "/people/{name}/photo" || s[0].Requests != 8 {
		t.Errorf("%+v", s)
	}
}

// The file leaves out empty parts. A parameter that came first after a restart once stopped F12.
func TestAfterRestart(t *testing.T) {
	file, page := filepath.Join(t.TempDir(), File), attack.Event{Site: "s", Method: "GET", Path: "/a"}
	r := Open(file)
	r.add(page, &Shape{})
	if err := r.Save(); err != nil {
		t.Fatal(err)
	}
	r = Open(file)
	r.add(page, &Shape{Values: []Value{{In: model.InQuery, Name: "q", Length: 1}}})
	if p := r.Pages("s"); len(p) != 1 || p[0].Requests != 2 || len(p[0].Fields) != 1 {
		t.Errorf("%+v", p)
	}
	for _, damaged := range []string{"null", `{"s":null}`, `{"s":{"GET /a":null}}`, `{"s":{"GET /a":{}}}`, `{"s":{"GET /a":{"path":"/a","fields":{"query:q":null}}}}`} {
		if err := os.WriteFile(file, []byte(damaged), 0o600); err != nil {
			t.Fatal(err)
		}
		r := Open(file)
		r.add(page, &Shape{Values: []Value{{In: model.InQuery, Name: "q", Length: 1}}})
		if s := Suggest(r.Pages("s"), nil); len(s) != 1 {
			t.Errorf("%s: %+v", damaged, s)
		}
	}
}
