package report

import (
	"cmp"
	"slices"
	"strings"
)

// final is the group that a key ends up in, once pages of a folder are taken together.
func (b *Builder) final(k key) key {
	if k.folder != "/" && b.pages[k.parent()] > siblings {
		return k.parent()
	}
	return k
}

// Report returns the result: what most visitors ran into comes first.
func (b *Builder) Report() Report {
	merged := map[key]*Group{}
	for k, g := range b.groups {
		f := b.final(k)
		m := merged[f]
		if m == nil {
			whole := *g
			whole.visitors = map[string]bool{}
			merged[f], m = &whole, &whole
			m.Requests = 0
			if f != k {
				m.PathKind, m.Path = "prefix", k.folder
			}
		}
		m.add(g)
	}
	keys := make([]key, 0, len(merged))
	for k, g := range merged {
		g.Visitors, g.Fixed = len(g.visitors), g.Check() != nil
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(x, y key) int {
		a, b := merged[x], merged[y]
		return cmp.Or(cmp.Compare(b.Visitors, a.Visitors), cmp.Compare(b.Requests, a.Requests), cmp.Compare(a.RuleID, b.RuleID),
			strings.Compare(a.Path, b.Path), strings.Compare(a.Target, b.Target))
	})
	out := b.out
	out.Visitors, out.Hidden = len(b.visitors), max(0, len(keys)-maxGroups)
	out.Groups, out.Kinds = []Group{}, []Kind{}
	index := map[key]int{}
	for i, k := range keys[:min(len(keys), maxGroups)] {
		index[k] = i
		out.Groups = append(out.Groups, *merged[k])
	}
	out.Kinds = b.kinds(index)
	return out
}

func (g *Group) add(other *Group) {
	g.Requests += other.Requests
	g.Local = g.Local || other.Local
	g.First = min(g.First, other.First)
	if other.Last > g.Last {
		g.Last, g.Value, g.Method = other.Last, other.Value, other.Method
	}
	for v := range other.visitors {
		note(g.visitors, v, maxVisitors)
	}
}
