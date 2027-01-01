package waf

// size-exception: what turns one kind of body into another reads best beside the test.

// The same attack, sent in the other ways that an app may accept.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"mime/multipart"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
)

const formType = "application/x-www-form-urlencoded"

// as sends the body of a request as another kind; an empty kind says nothing.
func (r request) as(kind string, body []byte, more ...[2]string) request {
	out := request{Method: r.Method, Path: r.Path, Body: body, Header: slices.Clone(more)}
	for _, h := range r.Header {
		if !strings.EqualFold(h[0], "Content-Type") {
			out.Header = append(out.Header, h)
		}
	}
	if kind != "" {
		out.Header = append(out.Header, [2]string{"Content-Type", kind})
	}
	return out
}

func (r request) kind() string {
	for _, h := range r.Header {
		if strings.EqualFold(h[0], "Content-Type") {
			return h[1]
		}
	}
	return ""
}

func asUpload(fields url.Values) (kind string, body []byte) {
	var out bytes.Buffer
	w := multipart.NewWriter(&out)
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		for _, v := range fields[name] {
			_ = w.WriteField(name, v)
		}
	}
	_ = w.Close()
	return w.FormDataContentType(), out.Bytes()
}

// flat writes JSON like a form: a[b][0]=c.
func flat(out url.Values, name string, v any) {
	inside := func(key string) string {
		if name == "" {
			return key
		}
		return name + "[" + key + "]"
	}
	switch x := v.(type) {
	case map[string]any:
		for k, one := range x {
			flat(out, inside(k), one)
		}
	case []any:
		for i, one := range x {
			flat(out, inside(fmt.Sprint(i)), one)
		}
	case nil:
	default:
		out.Add(name, fmt.Sprint(x))
	}
}

// deep is the other way round: a[b]=c becomes {"a":{"b":"c"}}.
func deep(fields url.Values) map[string]any {
	out := map[string]any{}
	for name, v := range fields {
		path, at := strings.Split(strings.ReplaceAll(name, "]", ""), "["), out
		for _, p := range path[:len(path)-1] {
			next, ok := at[p].(map[string]any)
			if !ok {
				next = map[string]any{}
				at[p] = next
			}
			at = next
		}
		if last := path[len(path)-1]; last != "" {
			at[last] = v[0]
		} else {
			at["0"], at["1"] = v[0], v[len(v)-1]
		}
	}
	return out
}

// otherWays returns the same fields in other kinds of bodies, by a name for each.
func (r request) otherWays() map[string]request {
	out := map[string]request{}
	if strings.HasPrefix(r.kind(), formType) {
		fields, err := url.ParseQuery(string(r.Body))
		if err != nil || len(fields) == 0 {
			return nil
		}
		raw, _ := json.Marshal(deep(fields))
		out["as JSON"], out["as JSON without saying so"] = r.as("application/json", raw), r.as("text/plain", raw)
		kind, body := asUpload(fields)
		out["as an upload"] = r.as(kind, body)
		out["without a type"], out["as an unknown type"], out["as text"] = r.as("", r.Body), r.as("application/x-thing", r.Body), r.as("text/plain", r.Body)
		out["as a picture"] = r.as("image/png", r.Body)
		out["packed"] = r.as(formType, []byte("\x1f\x8b\x08\x00"), [2]string{"Content-Encoding", "gzip"})
		return out
	}
	var object map[string]any
	if json.Unmarshal(r.Body, &object) != nil {
		return nil
	}
	fields := url.Values{}
	flat(fields, "", object)
	kind, body := asUpload(fields)
	out["as a form"], out["as an upload"] = r.as(formType, []byte(fields.Encode())), r.as(kind, body)
	return out
}

// unread are the attacks that stay possible in theory, each with why that is no gap in practice.
var unread = map[string]string{
	"CVE-2022-22965":  "without an address of the flaw, a body that the filter cannot read is refused nowhere",
	"CVE-2023-6000":   "the same, and PHP takes fields only from a form that says so",
	"CVE-2026-104736": "the same",
	"CVE-2026-61511":  "the same",
	"LARAVEL-DEBUG":   "the same",
	"CVE-2026-85706":  "all of an API is no address of a flaw, and the app takes fields only from bodies that say what they are",
	"CVE-2023-7028":   "the same",
	"CVE-2023-40044":  "the field can have any name, and its content is in base64",
	"CVE-2026-48356":  "the app takes only JSON",
	"CVE-2026-72898":  "the app takes only JSON",
}

// oneKind are the apps that take only one kind of body.
var oneKind = map[string]bool{"LARAVEL-DEBUG": true, "CVE-2026-48356": true, "CVE-2026-72898": true}

func TestEveryPatchReadsTheOtherWays(t *testing.T) {
	all, tried, missed := attacks(t), 0, map[string][]string{}
	for _, p := range patch.BuiltIn().Patches {
		one := Patches(&patch.Catalogue{Patches: []patch.Patch{p}}, &model.Patches{Modes: map[string]string{p.ID: model.PatchBlock}}, "")
		if !strings.Contains(one, "ARGS_POST") {
			continue
		}
		for _, mode := range []string{model.WAFPatches, model.WAFLearn} {
			f := Filter{Patches: map[string]string{"": one}}
			if mode == model.WAFLearn {
				f.Rules = rules(t).Rules
			}
			w := load(t, site(mode), f)
			for _, a := range all[p.ID] {
				if status, _ := pass(w, a); status != 403 {
					continue
				}
				// only what depends on the body can be missed
				if status, _ := pass(w, a.as("", nil)); status == 403 {
					continue
				}
				for name, r := range a.otherWays() {
					tried++
					if status, _ := pass(w, r); status != 403 {
						if slices.Contains([]string{"as JSON", "as a form", "as an upload"}, name) && !oneKind[p.ID] {
							t.Errorf("%s misses a body that says what it is, %s", p.ID, name)
						}
						missed[p.ID] = append(missed[p.ID], mode+" "+name)
					}
				}
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(missed)) {
		if unread[id] == "" {
			t.Errorf("%s: %q", id, missed[id])
		}
	}
	for id := range unread {
		if len(missed[id]) == 0 {
			t.Errorf("%s needs no exception any more", id)
		}
	}
	if tried < 800 {
		t.Error("too few requests tried")
	}
	t.Logf("%d requests", tried)
}
