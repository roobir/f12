package patch

// Bodies that the filter cannot take apart, or that are not what they say. A patch looks for a field, and finds none in them, while
// an app that takes the same body can still read it. So each patch also has rules about such bodies, at the address that it protects.

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Marks that Prepare sets for the rules of patches.
const (
	unread = "TX:f12_unread" // the body is damaged, or has more fields than the filter takes
	opaque = "TX:f12_opaque" // it is packed, or calls itself a picture or a file, or is not in UTF-8
)

// Prepare marks these bodies. It also makes the engine keep bodies of a kind that it does not take apart. The numbers are for local use.
const Prepare = `SecRule REQBODY_PROCESSOR "!@rx ^(?i:urlencoded|multipart|xml|json)$" "id:190900,phase:1,t:none,noauditlog,ctl:requestBodyProcessor=RAW"
SecRule INBOUND_DATA_ERROR "@eq 0" "id:190901,phase:2,t:none,pass,noauditlog,chain"
  SecRule REQBODY_ERROR|MULTIPART_STRICT_ERROR "!@eq 0" "t:none,setvar:tx.f12_unread=1"
SecRule ARGUMENTS_LIMIT_REACHED "@eq 1" "id:190902,phase:2,t:none,pass,noauditlog,setvar:tx.f12_unread=1"
SecRule REQUEST_HEADERS:Content-Encoding "!@rx ^\s*(?i:identity)?\s*$" "id:190903,phase:1,t:none,pass,noauditlog,setvar:tx.f12_opaque=1"
SecRule REQUEST_HEADERS:Content-Type "@rx ` + Binary + `" "id:190904,phase:1,t:none,pass,noauditlog,setvar:tx.f12_opaque=1"
SecRule REQUEST_BODY "@rx ^(?:\xff\xfe|\xfe\xff|\x00+[\[{]|[\[{]\x00)" "id:190905,phase:2,t:none,pass,noauditlog,setvar:tx.f12_opaque=1"
SecRule &REQUEST_HEADERS:Content-Type "@eq 0" "id:190906,phase:1,t:none,pass,noauditlog,setvar:tx.f12_unsaid=1"
SecRule REQUEST_HEADERS:Content-Type "!@rx ^\s*(?i:application/x-www-form-urlencoded|multipart/form-data)" "id:190907,phase:1,t:none,pass,noauditlog,setvar:tx.f12_unsaid=1"`

// Binary are the kinds of content that the filter does not read.
const Binary = `(?i)^(?:image/(?:png|jpeg|gif|webp|avif|heic)|audio/|video/|application/(?:octet-stream|grpc|x-protobuf|protobuf|pdf|zip|gzip|x-gzip|x-tar|vnd\.docker\.image|vnd\.oci\.image\.layer))`

// startsJSON is how JSON can start, also for programs that take a mark for UTF-8 or a comment before it.
const startsJSON = `^(?:\xef\xbb\xbf)?(?:\s|/\*(?:[^*]|\*+[^*/])*\*+/|//[^\n]*\n|#[^\n]*\n)*[\[{]`

// short is the length up to which a part of an address fits too many apps.
const short = 5

// wholeAPI is a part that all of an API shares, with its uploads and pictures.
var wholeAPI = regexp.MustCompile(`^/?(?:api|rest|ajax)(?:/v?[0-9.]+)?(?:/files?)?/?$`)

// hidden returns the rules about such bodies.
func (p Patch) hidden() []Rule {
	var out []Rule
	known := map[string]bool{}
	add := func(r Rule) {
		if text := fmt.Sprint(r); !known[text] && len(p.Rules)+len(out) < perPatch {
			known[text], out = true, append(out, r)
		}
	}
	for _, r := range p.Rules {
		scope, body := Rule{}, Rule{}
		for _, c := range r {
			if c.needsBody() {
				body = append(body, c)
			} else {
				scope = append(scope, c)
			}
		}
		if len(body) == 0 || !slices.ContainsFunc(scope, Condition.place) {
			continue // all addresses of a site would be too many
		}
		keys, json := fields(body)
		exact := slices.ContainsFunc(scope, Condition.exact)
		if exact {
			marks := []string{unread}
			if slices.ContainsFunc(body, Condition.readsFields) {
				marks = append(marks, opaque)
			}
			add(append(slices.Clone(scope), Condition{On: marks, Operator: "eq", Value: "1"}))
		}
		if form := unsaidForm(body, exact); !json && len(form) > 0 {
			add(slices.Concat(scope, Rule{{On: []string{unsaid}, Operator: "eq", Value: "1"}}, form))
		}
		if !json || keys == "" && !exact {
			continue
		}
		undeclared := append(slices.Clone(scope), Condition{On: []string{"REQUEST_BODY"}, Operator: "rx", Value: startsJSON})
		if keys != "" {
			undeclared = append(undeclared, Condition{On: []string{"REQUEST_BODY"}, Transform: []string{"jsDecode"}, Operator: "rx", Value: `(?i)['"](?:` + keys + `)['"]`})
		}
		add(undeclared)
	}
	return out
}

// lastName leaves out the places in a list, such as the end of tags.0 and tags[0].
func lastName(path string) string {
	parts := strings.Split(path, ".")
	for i := len(parts) - 1; i > 0; i-- {
		if name, _, _ := strings.Cut(parts[i], "["); strings.Trim(name, "0123456789") != "" {
			return name
		}
	}
	name, _, _ := strings.Cut(parts[0], "[")
	return name
}

// place reports whether a condition says where the flaw is. For some frameworks that is a header of their own instead of an address.
func (c Condition) place() bool {
	return slices.ContainsFunc(c.On, func(on string) bool {
		return on == "REQUEST_FILENAME" || strings.HasPrefix(on, "REQUEST_URI") || on == "REQUEST_HEADERS_NAMES"
	})
}

// readsFields leaves out uploads: a body that is a file as a whole has no part with a name.
func (c Condition) readsFields() bool {
	return slices.ContainsFunc(c.On, func(on string) bool { return strings.HasPrefix(on, "ARGS_POST") || on == "REQUEST_BODY" })
}

func (c Condition) exact() bool {
	return c.place() && !wholeAPI.MatchString(c.Value) && (len(c.Value) > short || c.Operator == "streq" || c.Operator == "endsWith" && strings.HasPrefix(c.Value, "/") && c.Value != "/")
}

// fields reports whether conditions look into JSON, and returns an expression for the names there. It is empty if one can be anything.
func fields(body Rule) (names string, json bool) {
	var all []string
	anything := false
	for _, c := range body {
		for _, on := range c.On {
			path, inside := strings.CutPrefix(on, "ARGS_POST:json.")
			if on == "ARGS_POST_NAMES" && strings.Contains(c.Value, "json") {
				path, inside = strings.CutPrefix(strings.TrimSuffix(c.Value, "."), "json.")
				if !inside || c.Operator == "rx" {
					json, anything = true, true
					continue
				}
			}
			if strings.HasPrefix(on, "ARGS_POST:/") && strings.Contains(on, "json") {
				json, anything = true, true
			}
			if !inside {
				continue
			}
			json = true
			name := regexp.QuoteMeta(lastName(path))
			if !slices.Contains(all, name) {
				all = append(all, name)
			}
		}
	}
	if anything {
		return "", json
	}
	return strings.Join(all, "|"), json
}
