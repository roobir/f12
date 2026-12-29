package waf

// Every virtual patch against the attacks that it was made for.

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/corazawaf/coraza/v3"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
)

type request struct {
	Method string      `json:"method"`
	Path   string      `json:"path"`
	Header [][2]string `json:"header"`
	Body   []byte      `json:"body"`
}

// attacks are the tests that the patches had where they come from, by ID.
func attacks(t testing.TB) map[string][]request {
	raw, err := os.ReadFile("../patch/testdata/attacks.json")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]request{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func load(t testing.TB, s model.Site, f Filter) coraza.WAF {
	t.Helper()
	Register()
	w, err := coraza.NewWAF(coraza.NewWAFConfig().WithDirectives(Directives(s, model.DefaultWAFProfile, f)))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// pass sends a request through a filter and returns the status, or 0, and the patches that matched.
func pass(w coraza.WAF, r request) (int, []string) {
	tx := w.NewTransaction()
	defer tx.Close()
	tx.ProcessURI(r.Path, r.Method, "HTTP/1.1")
	tx.AddRequestHeader("Content-Length", strconv.Itoa(len(r.Body)))
	for _, h := range r.Header {
		if !strings.EqualFold(h[0], "Content-Length") {
			tx.AddRequestHeader(h[0], h[1])
		}
	}
	it := tx.ProcessRequestHeaders()
	if it == nil {
		if it, _, _ = tx.WriteRequestBody(r.Body); it == nil {
			it, _ = tx.ProcessRequestBody()
		}
	}
	found := []string{}
	for _, m := range tx.MatchedRules() {
		if p := patch.BuiltIn().ByRule(m.Rule().ID()); p != nil {
			found = append(found, p.ID)
		}
	}
	return status(it), found
}

func TestEveryPatchStopsItsAttack(t *testing.T) {
	all := attacks(t)
	for _, p := range patch.BuiltIn().Patches {
		f := Filter{Patches: map[string]string{"": Patches(&patch.Catalogue{Patches: []patch.Patch{p}}, &model.Patches{Modes: map[string]string{p.ID: model.PatchBlock}}, "")}}
		w := load(t, site(model.WAFPatches), f)
		stopped := 0
		for _, a := range all[p.ID] {
			if status, _ := pass(w, a); status == 403 {
				stopped++
			}
		}
		if stopped == 0 {
			t.Errorf("%s (%s) stops none of %d attacks", p.ID, p.Product, len(all[p.ID]))
		} else if stopped < len(all[p.ID]) {
			t.Logf("%s stops %d of %d requests", p.ID, stopped, len(all[p.ID]))
		}
	}
}

func BenchmarkFilter(b *testing.B) {
	r := request{Method: "POST", Path: "/api/items/3?page=2&sort=name", Body: []byte(`{"name":"A new item","price":42,"tags":["a","b"],"text":"Some ordinary words that somebody typed."}`),
		Header: [][2]string{{"Host", "example.com"}, {"Content-Type", "application/json"}, {"User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"},
			{"Accept", "application/json"}, {"Cookie", "session=0123456789abcdef; theme=dark"}, {"Referer", "https://example.com/items"}}}
	all := Patches(patch.BuiltIn(), nil, "")
	f := rules(b)
	with := f
	with.Patches = map[string]string{"": all}
	for _, c := range []struct {
		name string
		mode string
		f    Filter
	}{{"rules", model.WAFBlock, f}, {"rules and patches", model.WAFBlock, with}, {"only patches", model.WAFPatches, with}, {"nothing", model.WAFPatches, f}} {
		w := load(b, site(c.mode), c.f)
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				pass(w, r)
			}
		})
	}
	b.Logf("%d KB of directives", len(all)>>10)
}
