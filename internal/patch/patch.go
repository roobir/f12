// Package patch holds virtual patches: small, exact rules against one known flaw each. A patch wins time until the
// app itself is updated. The rules are data, and this package alone turns them into directives for the firewall.
package patch

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

// Patch is protection against one flaw.
type Patch struct {
	// Number never changes and is never used again: the numbers of the rules come from it.
	Number int    `json:"number"`
	ID     string `json:"id"` // such as CVE-2025-55182
	// Product is what has the flaw, and Effect what an attacker can do.
	Product string `json:"product"`
	Effect  string `json:"effect"`
	About   string `json:"about"`
	Group   string `json:"group"`
	// Caution says which harmless requests it can stop. Such a patch only watches until somebody chooses more.
	Caution string `json:"caution,omitempty"`
	Source  string `json:"source"`
	Rules   []Rule `json:"rules"` // one that matches is enough
}

// Rule is a list of conditions that must all hold.
type Rule []Condition

// Condition compares parts of a request with a value.
type Condition struct {
	On        []string `json:"on"` // such as REQUEST_FILENAME or ARGS_GET:id
	Count     bool     `json:"count,omitempty"`
	Transform []string `json:"transform,omitempty"`
	Operator  string   `json:"operator"`
	Value     string   `json:"value,omitempty"`
}

// Catalogue is a list of patches with a version of its own.
type Catalogue struct {
	Version string  `json:"version"`
	Patches []Patch `json:"patches"`
}

//go:embed catalogue.json
var builtIn []byte

// BuiltIn returns the patches that came with this version of F12.
var BuiltIn = sync.OnceValue(func() *Catalogue {
	c, err := Read(builtIn)
	if err != nil {
		panic(err) // it is part of the program, and tests read it
	}
	return c
})

// Read parses a catalogue and checks every patch in it.
func Read(raw []byte) (*Catalogue, error) {
	var c Catalogue
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("read the virtual patches: %w", err)
	}
	return &c, c.check()
}

// Find returns the patch with an ID, or nil.
func (c *Catalogue) Find(id string) *Patch {
	for i := range c.Patches {
		if c.Patches[i].ID == id {
			return &c.Patches[i]
		}
	}
	return nil
}

// Numbers of rules. The Core Rule Set has none of these.
const (
	FirstRule = 500_000
	LastRule  = 599_999
	perPatch  = 10
)

// IsRule reports whether a rule of the firewall belongs to a virtual patch.
func IsRule(id int) bool { return id >= FirstRule && id <= LastRule }

// RuleIDs returns the first and the last number that rules of the patch with this rule can have.
func RuleIDs(id int) (first, last int) {
	first = id - id%perPatch
	return first, first + perPatch - 1
}

// ByRule returns the patch that a rule belongs to, or nil.
func (c *Catalogue) ByRule(id int) *Patch {
	for i := range c.Patches {
		if IsRule(id) && c.Patches[i].Number == (id-FirstRule)/perPatch {
			return &c.Patches[i]
		}
	}
	return nil
}

// First is the number of the first rule of a patch.
func (p *Patch) First() int { return FirstRule + p.Number*perPatch }
