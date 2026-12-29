package exam

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func limit(n int64) *int64 { return &n }

// shop is a small app that uses everything a list can say.
func shop() model.EndpointList {
	file := model.Parameter{Name: "file", Type: model.TypeFile, Required: true}
	return model.EndpointList{ID: "shop", Name: "Shop",
		Schemas: map[string]json.RawMessage{"user": json.RawMessage(`{"type":"object","additionalProperties":false,"required":["name"],
			"properties":{"name":{"type":"string","maxLength":20},"age":{"type":"integer","maximum":150},"photo":{"type":"string"}}}`)},
		Endpoints: []model.Endpoint{
			{Path: "/", Methods: []string{"GET"}},
			{Path: "/static/*", Methods: []string{"GET"}, AnyParameter: true},
			{Path: "/static/private/*", Methods: []string{"DELETE"}},
			{Path: "/users/{id}", Methods: []string{"GET"}, Parameters: []model.Parameter{{Name: "id", In: model.InPath, Type: model.TypeWhole}}},
			{Path: "/users/me", Methods: []string{"GET"}, Parameters: []model.Parameter{{Name: "full", In: model.InQuery, Type: model.TypeYesNo}}},
			{Path: "/users", Methods: []string{"POST"}, Body: &model.Body{Types: []string{"application/json"}, Required: true, Schema: "user", MaxKB: 1, Base64: []string{"json.photo"}}},
			{Path: "/search", Methods: []string{"GET"}, Parameters: []model.Parameter{
				{Name: "q", In: model.InQuery, Type: model.TypeText, Min: limit(2), Max: limit(10), Required: true},
				{Name: "page", In: model.InQuery, Type: model.TypeWhole, Min: limit(1), Max: limit(100)},
				{Name: "sort", In: model.InQuery, Type: model.TypeText, Values: []string{"up", "down"}},
				{Name: "tag", In: model.InQuery, Type: model.TypeText, Pattern: "[a-z]+", Many: true},
				{Name: "state", In: model.InQuery, Type: model.TypeBase64},
				{Name: "X-Request", In: model.InHeader, Type: model.TypeUUID},
				{Name: "lang", In: model.InCookie, Type: model.TypeText, Pattern: "[a-z]{2}"}}},
			{Path: "/login", Methods: []string{"POST"}, Body: &model.Body{Types: []string{"application/x-www-form-urlencoded"}, Required: true, Fields: []model.Parameter{
				{Name: "user", Type: model.TypeEmail, Required: true}, {Name: "password", Type: model.TypeText, Max: limit(20), Required: true}}}},
			{Path: "/upload", Methods: []string{"POST"}, Body: &model.Body{Types: []string{"multipart/form-data"}, Fields: []model.Parameter{file, {Name: "title", Type: model.TypeText}}}},
			{Path: "/editor", Methods: []string{"POST"}, RulesOff: []int{941100, 941110, 941160, 941390}, AnyParameter: true},
			{Path: "/strict", Methods: []string{"GET"}, Level: 4, AnyParameter: true},
		}}
}

func form(body string) Case {
	return Case{Method: "POST", Path: "/login", Body: body}
}

func sent(path, kind, body string) Case {
	return Case{Method: "POST", Path: path, Headers: map[string]string{"Content-Type": kind}, Body: body}
}

func upload(field, name string) Case {
	return sent("/upload", "multipart/form-data; boundary=xx", "--xx\r\nContent-Disposition: form-data; name=\""+field+"\"; filename=\""+name+"\"\r\nContent-Type: image/png\r\n\r\nabc\r\n--xx--\r\n")
}

func get(path string, headers ...string) Case {
	c := Case{Method: "GET", Path: path, Headers: map[string]string{}}
	for i := 0; i+1 < len(headers); i += 2 {
		c.Headers[headers[i]] = headers[i+1]
	}
	return c
}

func method(m, path string, headers ...string) Case {
	c := get(path, headers...)
	c.Method = m
	return c
}

func TestEndpoints(t *testing.T) {
	const js, evil = "application/json", "<script>alert(1)</script>"
	b64 := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	fine := []Case{
		get("/"), get("/static/a.css?v=1"), method("HEAD", "/static/a.css"), get("/users/12"), get("/users/12/"), get("/users/me?full=true"),
		get("/search?q=hello&page=3&sort=up&tag=a&tag=b"), get("/search?q=hello&sort="), get("/search?q=%C3%A9%C3%A9%C3%A9%C3%A9%C3%A9%C3%A9%C3%A9%C3%A9%C3%A9%C3%A9"),
		get("/search?q=hello", "X-Request", "123e4567-e89b-12d3-a456-426614174000", "Cookie", "lang=en; other=1"),
		get("/search?q=hello&state=" + strings.TrimRight(b64("next=/home"), "=")),
		sent("/users", js, `{"name":"Ann","age":30}`), sent("/users", js+"; charset=utf-8", `{"name":"Ann"}`), sent("/users", js, `{"name":"Ann","photo":"`+b64("just a text")+`"}`),
		form("user=ann%40example.com&password=secret"), upload("file", "a.png"), method("DELETE", "/static/private/a"),
		method("OPTIONS", "/users/12", "Access-Control-Request-Method", "GET", "Origin", "https://a.example"),
		get("/static/privates/a"), get("/static//b.css"), get("/users/1234567890123456789"), get("/strict"), method("POST", "/editor?text="+"%3Cscript%3Ealert(1)%3C/script%3E"),
	}
	refused := []Case{
		get("/admin"), get("/users/abc"), get("/users/1%0Ax"), get("/users/12/files"), get("/users//12"), method("POST", "/users/12"), method("DELETE", "/static/a"),
		get("/static/private/a"), get("/static/../admin"), get("/static/%2e%2e/admin"), get("/static/..%2fadmin"), get("/static/..;/admin"), get("/static/..%5cadmin"), get("/static/%252e%252e/admin"),
		get("/users%2f12"), get("/Users/12"), get("/users/me?full=maybe"), get("/users/me?other=1"), get("/?a=1"), method("OPTIONS", "/users/12"),
		get("/static//private/a"), get("/static/Private/a"), get("/static/private;v=1/a"), get("/static/private//a"), get("/search?q=hello&page=9999999999999999999"),
		method("OPTIONS", "/users/12", "Access-Control-Request-Method", "GET"),
		method("OPTIONS", "/users/12", "Access-Control-Request-Method", "GET", "Origin", "https://a.example", "Content-Length", "5"),
		get("/search"), get("/search?q="), get("/search?q=a"), get("/search?q=" + strings.Repeat("a", 11)), get("/search?q=" + strings.Repeat("%C3%A9", 21)),
		get("/search?q=hello&q=other"), get("/search?q=hello&page=0"), get("/search?q=hello&page=101"), get("/search?q=hello&page=1%0A2"), get("/search?q=hello&page=1e1"),
		get("/search?q=hello&sort=left"), get("/search?q=hello&tag=a&tag=B"), get("/search?q=hello&Q=x"), get("/search?q=hello&state=*"),
		get("/search?q=hello&state=" + strings.TrimRight(b64(evil), "=")), get("/search?q=hello", "X-Request", "1"), get("/search?q=hello", "Cookie", "lang=english"),
		get("/search?q=hello", "Content-Length", "5"),
		sent("/users", js, `{"age":30}`), sent("/users", js, `{"name":"Ann","admin":true}`), sent("/users", js, `{"name":"Ann","age":"30"}`), sent("/users", js, `[]`),
		sent("/users", js, `{"name":"Ann"`), sent("/users", "text/plain", `{"name":"Ann"}`), sent("/users", "application/jsonp", `{"name":"Ann"}`),
		sent("/users", js, `{"name":"`+strings.Repeat("a", 1100)+`"}`), method("POST", "/users"), sent("/users", js, `{"name":"Ann","photo":"`+b64(evil)+`"}`),
		sent("/search?q=hello", js, `{}`),
		form("user=ann&password=secret"), form("user=ann%40example.com"), form("user=ann%40example.com&password=secret&role=admin"), form("user=ann%40example.com&password=" + strings.Repeat("a", 21)),
		form("user=ann%40example.com&password=%3Cscript%3Ealert(1)%3C/script%3E"), sent("/login?user=ann%40example.com", "application/x-www-form-urlencoded", "password=secret"),
		upload("other", "a.png"), sent("/upload", "multipart/form-data; boundary=xx", "--xx\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nabc\r\n--xx--\r\n"),
		get("/strict?a=%E2%82%AC!!--"), get("/static/a?b=%3Cscript%3Ealert(1)%3C/script%3E"),
	}
	list := shop()
	config := &model.Config{Endpoints: []model.EndpointList{list}}
	f := rules(t)
	f.Config, f.Schemas = config, t.TempDir()
	for _, mode := range []string{model.WAFBlock, model.WAFLearn, model.WAFPatches} {
		s := model.Site{ID: "s", Name: "s", Enabled: true, Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: mode, EndpointsID: "shop", Endpoints: model.PatchBlock}}
		got, err := ask(t.Context(), s, model.DefaultWAFProfile, f, "x.test", slices.Concat(fine, refused))
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range slices.Concat(fine, refused) {
			attack := strings.Contains(c.Path+c.Body, "script") || strings.Contains(c.Path+c.Body, b64(evil)[:12]) || strings.Contains(c.Path, "/strict")
			if attack && mode != model.WAFBlock {
				continue // the list alone lets these through
			}
			if want := i >= len(fine); got[i].stopped != want {
				t.Errorf("%s: %s: stopped %v, rules %v", mode, fmt.Sprintf("%s %s %v %.80s", c.Method, c.Path, c.Headers, c.Body), got[i].stopped, got[i].rules)
			}
		}
	}
}

func BenchmarkEndpoints(b *testing.B) {
	for _, n := range []int{0, 10, 100, 500} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			l := model.EndpointList{ID: "l"}
			for i := range n {
				l.Endpoints = append(l.Endpoints, model.Endpoint{Path: fmt.Sprintf("/api/thing%d/{id}/part", i), Methods: []string{"GET", "POST"},
					Parameters: []model.Parameter{{Name: "page", In: model.InQuery, Type: model.TypeWhole, Max: limit(100)}}})
			}
			f := rulesFor(b)
			s := model.Site{ID: "s", Kind: model.KindHTTP, WAF: model.SiteWAF{Mode: model.WAFBlock}}
			if n > 0 {
				f.Config, s.WAF.EndpointsID, s.WAF.Endpoints = &model.Config{Endpoints: []model.EndpointList{l}}, "l", model.PatchBlock
			}
			c := []Case{get("/api/thing7/12/part?page=3")}
			for len(c) < 200 {
				c = append(c, c[0])
			}
			for b.Loop() {
				if _, err := ask(b.Context(), s, model.DefaultWAFProfile, f, "x.test", c); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
