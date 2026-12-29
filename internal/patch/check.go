package patch

// What a catalogue may contain. New ones arrive without an update of F12. The signature says who made one, and these
// limits say what the worst mistake in it can do: a rule that matches too much, but never another directive.

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/release"
)

var (
	idRE = regexp.MustCompile(`^[A-Za-z0-9-]{3,40}$`)
	// After the colon stands a name, or an expression between slashes. Neither can end the directive.
	onRE      = regexp.MustCompile(`^([A-Z_]+)(:(?:[A-Za-z0-9_.\-\[\]]{1,120}|/[^/"'|,\s]{1,120}/|/\*|//@\*))?$`)
	variables = map[string]bool{ // true needs the body
		"REQUEST_FILENAME": false, "REQUEST_URI": false, "REQUEST_URI_RAW": false, "REQUEST_METHOD": false, "REQUEST_PROTOCOL": false,
		"ARGS_GET": false, "ARGS_GET_NAMES": false, "REQUEST_HEADERS": false, "REQUEST_HEADERS_NAMES": false,
		"REQUEST_COOKIES": false, "REQUEST_COOKIES_NAMES": false,
		"ARGS_POST": true, "ARGS_POST_NAMES": true, "REQUEST_BODY": true, "FILES": true, "FILES_NAMES": true, "MULTIPART_PART_HEADERS": true, "XML": true,
	}
	operators  = []string{"rx", "streq", "beginsWith", "endsWith", "contains", "detectSQLi", "detectXSS", "gt", "ge", "lt", "le", "eq"}
	transforms = []string{"lowercase", "uppercase", "length", "trim", "urlDecode", "urlDecodeUni", "base64Decode", "normalizePath",
		"removeWhitespace", "removeNulls", "htmlEntityDecode", "jsDecode"}
	groups = []string{GroupWeb, GroupHome, GroupWordPress, GroupBusiness, GroupDevelopment, GroupNetwork, GroupAI, GroupScan}
)

// Groups of patches, by what they protect.
const (
	GroupWeb         = "web"         // languages, frameworks and web servers
	GroupHome        = "home"        // apps that people run at home
	GroupWordPress   = "wordpress"   // WordPress and its plugins
	GroupBusiness    = "business"    // shops, mail, files and office apps
	GroupDevelopment = "development" // tools for building and running software
	GroupNetwork     = "network"     // firewalls, VPNs, routers, storage and cameras
	GroupAI          = "ai"          // tools around language models
	GroupScan        = "scan"        // files that nobody should ask for
)

const (
	maxPatches = 2000
	maxValue   = 4000
	maxChain   = 20
	maxCompile = 60_000 // characters of all expressions together, for the memory of the filter
)

func (c *Catalogue) check() error {
	if _, err := release.ParseVersion(c.Version); err != nil {
		return err
	}
	if len(c.Patches) == 0 || len(c.Patches) > maxPatches {
		return errors.New("a catalogue needs 1 to 2000 virtual patches")
	}
	ids, numbers, size := map[string]bool{}, map[int]bool{}, 0
	for _, p := range c.Patches {
		if err := p.check(); err != nil {
			return fmt.Errorf("virtual patch %q: %w", p.ID, err)
		}
		if ids[strings.ToLower(p.ID)] || numbers[p.Number] {
			return fmt.Errorf("virtual patch %q is there twice", p.ID)
		}
		ids[strings.ToLower(p.ID)], numbers[p.Number] = true, true
		for _, r := range p.Rules {
			for _, k := range r {
				if k.Operator == "rx" {
					size += len(k.Value)
				}
			}
		}
	}
	if size > maxCompile {
		return errors.New("its expressions are too long together")
	}
	return nil
}

func (p Patch) check() error {
	switch {
	case !idRE.MatchString(p.ID):
		return errors.New("the ID is not valid")
	case p.Number < 1 || FirstRule+p.Number*perPatch > LastRule:
		return errors.New("the number is not valid")
	case p.Product == "" || p.Effect == "" || strings.ContainsAny(p.Product+p.Effect, "\"'\\%\r\n\x00"): // they become part of a directive
		return errors.New("the product and the effect must be plain text")
	case !slices.Contains(groups, p.Group):
		return fmt.Errorf("unknown group %q", p.Group)
	case len(p.Rules) == 0 || len(p.Rules) > perPatch:
		return errors.New("it needs 1 to 10 rules")
	}
	for _, r := range p.Rules {
		if len(r) == 0 || len(r) > maxChain {
			return errors.New("a rule needs 1 to 20 conditions")
		}
		for _, c := range r {
			if err := c.check(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c Condition) check() error {
	if len(c.On) == 0 {
		return errors.New("a condition looks at nothing")
	}
	for _, on := range c.On {
		m := onRE.FindStringSubmatch(on)
		if m == nil {
			return fmt.Errorf("%q cannot be looked at", on)
		}
		if _, known := variables[m[1]]; !known {
			return fmt.Errorf("%q cannot be looked at", on)
		}
	}
	for _, t := range c.Transform {
		if !slices.Contains(transforms, t) {
			return fmt.Errorf("unknown transformation %q", t)
		}
	}
	if !slices.Contains(operators, c.Operator) {
		return fmt.Errorf("unknown operator %q", c.Operator)
	}
	// "%{" would be replaced with something from the request, and a line break would start another directive.
	if len(c.Value) > maxValue || strings.ContainsAny(c.Value, "\r\n\x00") || strings.Contains(c.Value, "%{") ||
		strings.HasSuffix(c.Value, `\`) || strings.Contains(c.Value, `\"`) { // both would move the end of the text
		return errors.New("a value is too long or has characters that cannot be used")
	}
	if c.Value == "" && c.Operator != "detectSQLi" && c.Operator != "detectXSS" {
		return errors.New("a condition compares with nothing") // and would match everything
	}
	if c.Operator == "rx" {
		if _, err := regexp.Compile(c.Value); err != nil {
			return err
		}
	}
	return nil
}
