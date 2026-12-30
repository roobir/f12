package patch

import (
	"bytes"
	"crypto/ed25519"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/release"
)

func TestBuiltInIsSound(t *testing.T) {
	c := BuiltIn()
	for _, p := range c.Patches {
		if p.About == "" || !strings.HasPrefix(p.Source, "https://") {
			t.Errorf("%s does not say what it is and where it comes from", p.ID)
		}
		first, last := RuleIDs(FirstRule + p.Number*perPatch + 3)
		if c.ByRule(first).ID != p.ID || c.ByRule(last).ID != p.ID {
			t.Errorf("%s is not found by the number of its rules", p.ID)
		}
	}
	if c.Find("CVE-2025-55182") == nil || c.Find("CVE-0") != nil || c.ByRule(942100) != nil {
		t.Error("looking for a patch finds the wrong one")
	}
}

// A signed list with a mistake in it must never be able to say more than "look here for that".
func TestNothingEscapesFromADirective(t *testing.T) {
	good := func() Patch {
		return Patch{Number: 1, ID: "CVE-1", Product: "App", Effect: "Bad", Group: GroupWeb,
			Rules: []Rule{{{On: []string{"ARGS_GET:id"}, Operator: "contains", Value: `a "quoted" text`}}}}
	}
	p := good()
	if err := p.check(); err != nil {
		t.Fatal(err)
	}
	if d := p.Directives(true); !strings.Contains(d, `"@contains a \"quoted\" text"`) || strings.Count(d, "\n") != 0 {
		t.Errorf("the directive is %s", d)
	}
	for name, spoil := range map[string]func(*Patch){
		"a line break":           func(p *Patch) { p.Rules[0][0].Value = "x\nSecRuleEngine Off" },
		"a backslash at the end": func(p *Patch) { p.Rules[0][0].Value = `x\` },
		"an escaped quote":       func(p *Patch) { p.Rules[0][0].Value = `x\" "id:1` },
		"a variable":             func(p *Patch) { p.Rules[0][0].Value = "%{REQUEST_HEADERS.host}" },
		"nothing":                func(p *Patch) { p.Rules[0][0].Value = "" },
		"an unknown operator":    func(p *Patch) { p.Rules[0][0].Operator = "inspectFile" },
		"an unknown place":       func(p *Patch) { p.Rules[0][0].On = []string{"ENV"} },
		"a place with a quote":   func(p *Patch) { p.Rules[0][0].On = []string{`ARGS:x" "`} },
		"another action":         func(p *Patch) { p.Rules[0][0].Transform = []string{"none,exec:/bin/sh"} },
		"a quote in a name":      func(p *Patch) { p.Product = "App',deny,msg:'" },
		"a broken expression":    func(p *Patch) { p.Rules[0][0].Operator, p.Rules[0][0].Value = "rx", "(" },
		"no rules":               func(p *Patch) { p.Rules = nil },
		"a number too high":      func(p *Patch) { p.Number = 10_000 },
	} {
		p := good()
		spoil(&p)
		if p.check() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestSignedFile(t *testing.T) {
	public, key, _ := ed25519.GenerateKey(nil)
	other, _, _ := ed25519.GenerateKey(nil)
	now := time.Now()
	raw, err := Sign(BuiltIn(), Offer{Expires: now.Add(time.Hour), MinF12: "0.1.5"}, key)
	if err != nil {
		t.Fatal(err)
	}
	c, o, err := Open(raw, []ed25519.PublicKey{public})
	if err != nil || len(c.Patches) != len(BuiltIn().Patches) || c.Newer(BuiltIn()) {
		t.Fatalf("a good file: %v", err)
	}
	if _, _, err := Open(raw, []ed25519.PublicKey{other}); err == nil {
		t.Error("the wrong key was accepted")
	}
	raw[len(raw)-10] ^= 1
	if _, _, err := Open(raw, []ed25519.PublicKey{public}); err == nil {
		t.Error("a changed file was accepted")
	}
	at := func(v string) release.Version { r, _ := release.ParseVersion(v); return r }
	if o.Usable(at("0.1.5"), now) != nil || o.Usable(at("0.1.4"), now) == nil || o.Usable(at("0.1.5"), now.Add(2*time.Hour)) == nil {
		t.Error("the version or the date does not count")
	}
}

// Whoever gets only the file with the patches still gets the licence of the rules in it.
func TestSignedFileBringsItsLicence(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Sign(BuiltIn(), Offer{}, key)
	if err != nil {
		t.Fatal(err)
	}
	for _, words := range []string{"CrowdSec Hub", "Copyright (c) 2025 CrowdSecurity", "Permission is hereby granted"} {
		if !bytes.Contains(raw, []byte(words)) {
			t.Errorf("%q is missing", words)
		}
	}
}
