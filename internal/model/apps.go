package model

// Apps: what the attack filter has to know about an app whose normal requests look like attacks, such as one that
// stores files or programs. F12 knows some, and people can describe their own.

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Built-in apps that code refers to.
const (
	AppDAV = "webdav" // Nextcloud and others that synchronise files
	AppGit = "git"
)

// App describes the normal requests of an app. Everything that it does not name is searched as on other sites.
type App struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about,omitempty"`
	// Base is the built-in app that this one started as a copy of. Tests use the requests of that one.
	Base string `json:"base,omitempty"`
	// Methods, Types and Headers are allowed beside the usual ones, everywhere on the site.
	Methods []string  `json:"methods,omitempty"`
	Types   []string  `json:"types,omitempty"`
	Headers []string  `json:"headers,omitempty"`
	Parts   []AppPart `json:"parts"`
}

// AppPart is a group of requests that gets less searching. All conditions must hold.
type AppPart struct {
	Name string `json:"name"`
	// PathKind is prefix, exact or regex, compared with the decoded path.
	PathKind string   `json:"pathKind"`
	Path     string   `json:"path"`
	Methods  []string `json:"methods,omitempty"` // empty is any
	Types    []string `json:"types,omitempty"`   // of the body; empty is any

	Headers []string `json:"headers,omitempty"` // also allowed here
	// FileNames says that the path contains names of files that people chose.
	FileNames bool `json:"fileNames,omitempty"`
	// Body says that the body is a file, or something else that is not for the app itself.
	Body bool `json:"body,omitempty"`
	// Fields of a form or of JSON hold text that can contain anything. JSON fields start with "json.", and * stands for any part.
	Fields []string `json:"fields,omitempty"`
	// Parameters are the same in the address.
	Parameters []string `json:"parameters,omitempty"`
	Rules      []int    `json:"rules,omitempty"` // that are off here
}

//go:embed apps.json
var builtInApps []byte

// BuiltInApps returns the apps that F12 knows.
var BuiltInApps = sync.OnceValue(func() []App {
	var out []App
	if err := json.Unmarshal(builtInApps, &out); err != nil {
		panic(err) // it is part of the program, and tests read it
	}
	return out
})

// App returns the app with an ID, or nil for a site that is not special.
func (c *Config) App(id string) *App {
	for _, list := range [][]App{BuiltInApps(), c.Apps} {
		for i := range list {
			if list[i].ID == id {
				return &list[i]
			}
		}
	}
	return nil
}

// AppHeaders can be allowed. The Core Rule Set refuses them, because few apps use them and attacks do.
var AppHeaders = []string{"content-encoding", "content-range", "expect", "if", "lock-token", "x-http-method", "x-http-method-override", "x-method-override"}

const (
	maxParts   = 20
	maxEntries = 30 // of each list
	// MaxAppRules is how many directives an app may need: their numbers end where others begin.
	MaxAppRules = 800
)

// All of this ends up inside firewall directives. These expressions leave no way to end one.
var (
	appMethod = regexp.MustCompile(`^[A-Z][A-Z-]{1,30}$`)
	appType   = regexp.MustCompile(`^[a-z0-9][a-z0-9!#&^_.+-]{0,100}/[a-z0-9][a-z0-9!#&^_.+-]{0,100}$`)
	appField  = regexp.MustCompile(`^[A-Za-z0-9_.@$\[\]*-]{1,128}$`)
)

func (a App) validate(k checker) {
	for _, b := range BuiltInApps() {
		k.check(b.ID != a.ID, "id", "this app belongs to F12; make a copy to change it")
	}
	k.check(strings.TrimSpace(a.Name) != "", "name", "enter a name")
	k.check(len(a.Parts) <= maxParts, "parts", "an app can have %d parts", maxParts)
	a.lists(k, "", a.Methods, a.Types, a.Headers)
	rules := 0
	for _, p := range a.Parts {
		name := "part " + p.Name + ": "
		a.lists(k, name, p.Methods, p.Types, p.Headers)
		k.check(len(p.Fields) <= maxEntries && len(p.Parameters) <= maxEntries && len(p.Rules) <= maxEntries, "parts", "%sa list can have %d entries", name, maxEntries)
		switch p.PathKind {
		case "prefix", "exact":
			k.check(exclusionPath.MatchString(p.Path), "parts", "%senter a path such as /api/files/, without special characters", name)
		case "regex":
			k.check(safeExpression(p.Path), "parts", "%s%q cannot be used as an expression", name, p.Path)
		default:
			k.bad("parts", "%schoose how to compare the path", name)
		}
		for _, f := range slices.Concat(p.Fields, p.Parameters) {
			k.check(appField.MatchString(f) && strings.Trim(f, "*.") != "", "parts", "%s%q is not the name of a field", name, f)
		}
		for _, id := range p.Rules {
			k.check(Excludable(id), "parts", "%srule %d cannot be switched off", name, id)
		}
		k.check(p.FileNames || p.Body || len(p.Fields)+len(p.Parameters)+len(p.Rules)+len(p.Headers) > 0, "parts", "%schoose what is normal here", name)
		rules += 1 + len(p.Fields)
	}
	k.check(rules <= MaxAppRules, "parts", "the app has too many parts and fields")
}

func (a App) lists(k checker, where string, methods, types, headers []string) {
	k.check(max(len(methods), len(types), len(headers)) <= maxEntries, "parts", "%sa list can have %d entries", where, maxEntries)
	for _, m := range methods {
		k.check(appMethod.MatchString(m) && m != "TRACE" && m != "CONNECT", "methods", "%s%q cannot be allowed as a method", where, m)
	}
	for _, t := range types {
		k.check(appType.MatchString(t), "types", "%s%q is not a content type such as application/json", where, t)
	}
	for _, h := range headers {
		k.check(slices.Contains(AppHeaders, h), "headers", "%sthe header %q cannot be allowed", where, h)
	}
}

func safeExpression(e string) bool {
	return e != "" && len(e) <= 500 && compiles(e) && !strings.ContainsAny(e, "\"\x00\r\n") && !strings.Contains(e, "%{") && !strings.HasSuffix(e, `\`)
}
