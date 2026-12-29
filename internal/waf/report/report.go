// Package report sums up what the attack filter found while a site was learning, so that somebody can
// decide what to allow before the site starts to block.
package report

import (
	"fmt"
	"net/netip"
	"path"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/waf/attack"
)

const (
	maxGroups   = 300    // shown; an attacker can cause any number of them
	maxTracked  = 20_000 // while counting
	maxVisitors = 1000   // counted per group
	maxKinds    = 1000
	// siblings is how many pages below the same folder become one group: they are probably the same page
	// for different things, such as /photos/1 and /photos/2.
	siblings = 5
)

type key struct {
	rule           int
	target, folder string
	page           string // empty for a whole folder
}

// Builder counts events one by one, so that they need not fit into memory.
type Builder struct {
	groups   map[key]*Group
	pages    map[key]int // by folder
	events   map[string]*event
	visitors map[string]bool
	out      Report
}

// event is a set of keys, and how often it was seen.
type event struct {
	keys     []key
	requests int
}

// New returns an empty report.
func New() *Builder {
	return &Builder{groups: map[key]*Group{}, pages: map[key]int{}, events: map[string]*event{}, visitors: map[string]bool{}}
}

// Add counts an event. The newest have to come first.
func (b *Builder) Add(e attack.Event) {
	b.out.Requests++
	b.out.Lost += e.Dropped
	b.out.First = e.At
	b.out.Last = max(b.out.Last, e.At)
	note(b.visitors, e.Client, maxTracked)
	keys, name := []key{}, strings.Builder{}
	for _, r := range e.Rules {
		if patch.IsRule(r.ID) {
			r.Target = "" // a patch is only switched off as a whole
		}
		k := keyOf(r, e.Path)
		if slices.Contains(keys, k) {
			continue
		}
		g := b.group(k, r, e)
		if g == nil {
			continue
		}
		g.Requests++
		g.First, g.Last = e.At, max(g.Last, e.At)
		g.Local = g.Local || local(e.Client)
		note(g.visitors, e.Client, maxVisitors)
		keys = append(keys, k)
		fmt.Fprintf(&name, "%d %q %q %q\n", k.rule, k.target, k.folder, k.page)
	}
	if x := b.events[name.String()]; x != nil {
		x.requests++
	} else if len(b.events) < maxTracked {
		b.events[name.String()] = &event{keys, 1}
	}
}

func (b *Builder) group(k key, r attack.Rule, e attack.Event) *Group {
	if g := b.groups[k]; g != nil {
		return g
	}
	if len(b.groups) >= maxTracked {
		return nil
	}
	x := model.Exclusion{RuleID: r.ID, Target: r.Target, PathKind: "exact", Path: k.folder + k.page}
	g := &Group{Exclusion: x, Message: r.Message, Severity: r.Severity, Value: r.Value, Method: e.Method, visitors: map[string]bool{}}
	b.groups[k] = g
	b.pages[k.parent()]++
	return g
}

func (k key) parent() key { k.page = ""; return k }

func keyOf(r attack.Rule, page string) key {
	folder, name := path.Split(page)
	return key{r.ID, r.Target, folder, name}
}

func note(seen map[string]bool, client string, limit int) {
	if len(seen) < limit {
		seen[client] = true
	}
}

func local(client string) bool {
	a, err := netip.ParseAddr(client)
	return err == nil && (a.Unmap().IsPrivate() || a.IsLoopback())
}
