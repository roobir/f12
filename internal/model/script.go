package model

// Scripts: what operators program themselves for their sites.

import (
	"strings"
	"unicode/utf8"
)

const (
	maxScript  = 16 << 10
	maxScripts = 5 // of a site
)

// Script is a small Lua program that changes requests and answers. See package plugins/script for what
// it can reach.
type Script struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"`
	// Refuse answers a request with an error if the script fails. Otherwise the request goes on as if
	// the script were not there.
	Refuse bool `json:"refuse"`
}

func (s Script) validate(k checker) {
	k.check(strings.TrimSpace(s.Source) != "", "source", "the script is empty")
	k.check(len(s.Source) <= maxScript, "source", "the script is longer than %d KB", maxScript>>10)
	// Lua would run compiled code, which could leave the sandbox. It starts with a control character.
	text := utf8.ValidString(s.Source) && !strings.ContainsFunc(s.Source, func(r rune) bool { return r < ' ' && !strings.ContainsRune("\t\r\n", r) })
	k.check(text, "source", "the script has characters that are not text")
	k.check(strings.Contains(s.Source, "envoy_on_request") || strings.Contains(s.Source, "envoy_on_response"), "source",
		"the script needs a function envoy_on_request or envoy_on_response")
}

func (s Site) validateScripts(k checker, scripts map[string]bool) {
	k.check(len(s.ScriptIDs) == 0 || s.Kind == KindHTTP, "scriptIds", "scripts need a site that F12 decrypts")
	k.check(len(s.ScriptIDs) <= maxScripts, "scriptIds", "a site can have %d scripts", maxScripts)
	seen := map[string]bool{}
	for _, id := range s.ScriptIDs {
		k.check(scripts[id], "scriptIds", "a script no longer exists")
		k.check(!seen[id], "scriptIds", "a script is there twice")
		seen[id] = true
	}
}
