package model

import (
	"strings"
	"testing"
)

func TestBuiltInAppsPassTheirOwnRules(t *testing.T) {
	for _, a := range BuiltInApps() {
		a.ID = "copy-of-" + a.ID
		if err := (&Config{Apps: []App{a}}).Validate(); err != nil {
			t.Errorf("%s: %v", a.Name, err)
		}
	}
}

func TestAppsCannotChangeTheFilter(t *testing.T) {
	for name, spoil := range map[string]func(*App){
		"the ID of a built-in app": func(a *App) { a.ID = AppGit },
		"no name":                  func(a *App) { a.Name = " " },
		"a quote in a method":      func(a *App) { a.Methods = []string{"GET'"} },
		"TRACE":                    func(a *App) { a.Methods = []string{"TRACE"} },
		"a bar in a type":          func(a *App) { a.Types = []string{"text/html| |x/y"} },
		"another header":           func(a *App) { a.Headers = []string{"proxy"} },
		"a quote in a path":        func(a *App) { a.Parts[0].Path = `/x" "id:1` },
		"a broken expression":      func(a *App) { a.Parts[0].PathKind, a.Parts[0].Path = "regex", "(" },
		"a quote in an expression": func(a *App) { a.Parts[0].PathKind, a.Parts[0].Path = "regex", `^/x"` },
		"a variable":               func(a *App) { a.Parts[0].PathKind, a.Parts[0].Path = "regex", `^/x%{tx.y}` },
		"a comma in a field":       func(a *App) { a.Parts[0].Fields = []string{"a,ctl:ruleEngine=Off"} },
		"every field":              func(a *App) { a.Parts[0].Fields = []string{"*"} },
		"a rule that adds up":      func(a *App) { a.Parts[0].Rules = []int{949110} },
		"a part without a purpose": func(a *App) { a.Parts[0].Fields = nil },
	} {
		a := App{ID: "x", Name: "X", Parts: []AppPart{{PathKind: "prefix", Path: "/x", Fields: []string{"text"}}}}
		if err := (&Config{Apps: []App{a}}).Validate(); err != nil {
			t.Fatal(err)
		}
		spoil(&a)
		if err := (&Config{Apps: []App{a}}).Validate(); err == nil || strings.Contains(err.Error(), "panic") {
			t.Errorf("%s was accepted", name)
		}
	}
}
