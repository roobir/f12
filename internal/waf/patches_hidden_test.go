package waf

// Attacks on a known flaw in bodies that are not what they say, or that the filter cannot read.

import (
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
)

func typed(path, kind, body string, more ...[2]string) request {
	r := request{Method: "POST", Path: path, Header: append([][2]string{{"Host", "example.com"}, {"User-Agent", "Mozilla/5.0"}, {"Accept", "*/*"}}, more...), Body: []byte(body)}
	if kind != "" {
		r.Header = append(r.Header, [2]string{"Content-Type", kind})
	}
	return r
}

func TestPatchesReadDisguisedBodies(t *testing.T) {
	const where, attack = "/api/v1/validate/code", `{"code":"@exec('id')"}`
	f := rules(t)
	f.Patches = map[string]string{"": Patches(patch.BuiltIn(), &model.Patches{Modes: map[string]string{"CVE-2025-3248": model.PatchBlock}}, "")}
	attacks := map[string]request{
		"as JSON":             typed(where, "application/json", attack),
		"without a type":      typed(where, "", attack),
		"as text":             typed(where, "text/plain", attack),
		"as a form":           typed(where, "application/x-www-form-urlencoded", attack),
		"as an unknown type":  typed(where, "application/x-thing", attack),
		"as a picture":        typed(where, "image/png", attack),
		"as a file":           typed(where, "application/octet-stream", attack),
		"as XML":              typed(where, "text/xml", attack),
		"as an upload":        typed(where, "multipart/form-data; boundary=x", attack),
		"with a mark":         typed(where, "application/json", "\xef\xbb\xbf"+attack),
		"text with a mark":    typed(where, "text/plain", "\xef\xbb\xbf"+attack),
		"with a comment":      typed(where, "application/json", "/* a */"+attack),
		"text with a comment": typed(where, "", "// a\n/* b **/ "+attack),
		"with an escape":      typed(where, "text/plain", `{"\u0063ode":"@\u0065xec('id')"}`),
		"in UTF-16":           typed(where, "", "{\x00\"\x00c\x00"),
		"packed":              typed(where, "application/json", "\x1f\x8b\x08\x00", [2]string{"Content-Encoding", "gzip"}),
		"behind many fields":  typed(where, "application/json", `{`+strings.Repeat(`"a":1,`, 1100)+attack[1:]),
	}
	harmless := map[string]request{
		"ordinary JSON":           typed(where, "application/json", `{"code":"print(1)"}`),
		"text elsewhere":          typed("/notes", "text/plain", attack),
		"damaged JSON elsewhere":  typed("/notes", "application/json", "{"),
		"many fields elsewhere":   typed("/notes", "application/json", `{`+strings.Repeat(`"a":1,`, 1100)+`"b":1}`),
		"a picture elsewhere":     typed("/notes", "image/png", "\x89PNG"),
		"text with another field": typed(where, "text/plain", `{"name":"code"}x`[:8]+`":"y"}`),
		"a form":                  typed(where, "application/x-www-form-urlencoded", "a=b"),
		"without a body":          typed(where, "", ""),
	}
	for _, mode := range []string{model.WAFPatches, model.WAFLearn, model.WAFBlock} {
		w := load(t, site(mode), f)
		for name, r := range attacks {
			if status, _ := pass(w, r); status != 403 && (mode != model.WAFBlock || status != 400) {
				t.Errorf("%s, %s: %d", mode, name, status)
			}
		}
		for name, r := range harmless {
			if status, _ := pass(w, r); status != 0 && mode != model.WAFBlock {
				t.Errorf("%s, %s: %d", mode, name, status)
			}
		}
	}
}

// What a patch stops as JSON, it also stops when the body does not say that it is JSON.
func TestEveryPatchReadsUndeclaredJSON(t *testing.T) {
	all, tried := attacks(t), 0
	for _, p := range patch.BuiltIn().Patches {
		one := Patches(&patch.Catalogue{Patches: []patch.Patch{p}}, &model.Patches{Modes: map[string]string{p.ID: model.PatchBlock}}, "")
		if !strings.Contains(one, "ARGS_POST:json.") && !strings.Contains(one, "^json") {
			continue
		}
		w := load(t, site(model.WAFPatches), Filter{Patches: map[string]string{"": one}})
		for _, a := range all[p.ID] {
			if status, _ := pass(w, a); status != 403 || !strings.HasPrefix(strings.TrimSpace(string(a.Body)), "{") {
				continue
			}
			tried++
			for _, kind := range []string{"", "text/plain"} {
				hidden := request{Method: a.Method, Path: a.Path, Body: a.Body}
				for _, h := range a.Header {
					if !strings.EqualFold(h[0], "Content-Type") {
						hidden.Header = append(hidden.Header, h)
					}
				}
				if kind != "" {
					hidden.Header = append(hidden.Header, [2]string{"Content-Type", kind})
				}
				if status, _ := pass(w, hidden); status != 403 {
					t.Errorf("%s (%s) as %q: %d", p.ID, p.Product, kind, status)
				}
			}
		}
	}
	if tried < 15 {
		t.Errorf("only %d attacks tried", tried)
	}
}
