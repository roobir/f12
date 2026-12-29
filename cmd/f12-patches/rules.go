package main

// The language of the hub: conditions with "and" and "or", which become lists of conditions that must all hold.

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/patch"
)

type node struct {
	And       []node   `yaml:"and"`
	Or        []node   `yaml:"or"`
	Zones     []string `yaml:"zones"`
	Variables []string `yaml:"variables"`
	Transform []string `yaml:"transform"`
	Match     struct {
		Type  string `yaml:"type"`
		Value any    `yaml:"value"`
	} `yaml:"match"`
}

// The same names as in CrowdSec, pkg/appsec/appsec_rule/modsecurity.go, except for the whole address: its engine keeps
// it as it was sent, and Coraza has another name for that.
var (
	zones = map[string]string{"ARGS": "ARGS_GET", "ARGS_NAMES": "ARGS_GET_NAMES", "BODY_ARGS": "ARGS_POST", "BODY_ARGS_NAMES": "ARGS_POST_NAMES",
		"COOKIES": "REQUEST_COOKIES", "COOKIES_NAMES": "REQUEST_COOKIES_NAMES", "FILENAMES": "FILES", "FILES": "FILES", "FILES_NAMES": "FILES_NAMES",
		"HEADERS": "REQUEST_HEADERS", "HEADERS_NAMES": "REQUEST_HEADERS_NAMES", "METHOD": "REQUEST_METHOD", "PROTOCOL": "REQUEST_PROTOCOL",
		"URI": "REQUEST_FILENAME", "URI_FULL": "REQUEST_URI_RAW", "RAW_BODY": "REQUEST_BODY"}
	matches = map[string]string{"regex": "rx", "equals": "streq", "startsWith": "beginsWith", "endsWith": "endsWith", "contains": "contains",
		"libinjectionSQL": "detectSQLi", "libinjectionXSS": "detectXSS", "gt": "gt", "gte": "ge", "lt": "lt", "lte": "le", "eq": "eq"}
	transforms = map[string]string{"lowercase": "lowercase", "uppercase": "uppercase", "length": "length", "trim": "trim", "urldecode": "urlDecodeUni",
		"b64decode": "base64Decode", "normalizepath": "normalizePath", "normalize_path": "normalizePath"}
)

// rules returns the alternatives of a node. One of them is enough.
func (n node) rules() ([]patch.Rule, error) {
	if len(n.And) == 0 && len(n.Or) == 0 {
		c, err := n.condition()
		return []patch.Rule{{c}}, err
	}
	out := []patch.Rule{{}}
	if len(n.Zones) > 0 {
		c, err := n.condition()
		if err != nil {
			return nil, err
		}
		out = []patch.Rule{{c}}
	}
	for _, child := range n.And {
		more, err := child.rules()
		if err != nil {
			return nil, err
		}
		out = both(out, more)
	}
	either := []patch.Rule{}
	for _, child := range n.Or {
		more, err := child.rules()
		if err != nil {
			return nil, err
		}
		either = append(either, more...)
	}
	if len(either) > 0 {
		out = both(out, either)
	}
	return out, nil
}

func both(a, b []patch.Rule) []patch.Rule {
	out := []patch.Rule{}
	for _, x := range a {
		for _, y := range b {
			out = append(out, append(append(patch.Rule{}, x...), y...))
		}
	}
	return out
}

func (n node) condition() (patch.Condition, error) {
	c := patch.Condition{Operator: matches[n.Match.Type]}
	if len(n.Zones) == 0 || c.Operator == "" {
		return c, errors.New("a condition without a zone, or with an unknown match " + n.Match.Type)
	}
	if n.Match.Value != nil {
		c.Value = fmt.Sprint(n.Match.Value)
	}
	if c.Operator != "rx" && slices.Contains(n.Transform, "lowercase") {
		c.Value = strings.ToLower(c.Value) // some rules of the hub compare with capital letters, and never match
	}
	if err := printable(&c); err != nil {
		return c, err
	}
	for _, z := range n.Zones {
		on, ok := zones[strings.TrimSpace(z)]
		if !ok {
			return c, fmt.Errorf("unknown zone %q", z)
		}
		if len(n.Variables) == 0 {
			c.On = append(c.On, on)
		}
		for _, v := range n.Variables {
			c.On = append(c.On, on+":"+v)
		}
	}
	for _, t := range n.Transform {
		if t == "count" {
			c.Count = true
			continue
		}
		name, ok := transforms[t]
		if !ok {
			return c, fmt.Errorf("unknown transformation %q", t)
		}
		c.Transform = append(c.Transform, name)
	}
	return c, nil
}

// printable writes text that cannot stand in a directive as it is, such as a zero byte, as an expression.
func printable(c *patch.Condition) error {
	odd := func(r rune) bool { return r < ' ' || r == 0x7f }
	if !strings.ContainsFunc(c.Value, odd) && !strings.HasSuffix(c.Value, `\`) && !strings.Contains(c.Value, `\"`) {
		return nil
	}
	around, ok := map[string][2]string{"contains": {"", ""}, "streq": {"^", "$"}, "beginsWith": {"^", ""}, "endsWith": {"", "$"}}[c.Operator]
	if !ok {
		return fmt.Errorf("%q cannot be written down", c.Value)
	}
	var out strings.Builder
	for _, r := range c.Value {
		if odd(r) || r == '\\' || r == '"' {
			fmt.Fprintf(&out, `\x%02x`, r)
		} else {
			out.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	c.Operator, c.Value = "rx", around[0]+out.String()+around[1]
	return nil
}
