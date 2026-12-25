package report

import (
	"cmp"
	"fmt"
	"slices"
)

// kinds counts requests by the groups that they belong to. Group -1 is one that is not shown, and
// that nobody can allow here.
func (b *Builder) kinds(index map[key]int) []Kind {
	seen := map[string]*Kind{}
	for _, e := range b.events {
		groups := []int{}
		for _, k := range e.keys {
			i, shown := index[b.final(k)]
			if !shown {
				i = -1
			}
			groups = append(groups, i)
		}
		slices.Sort(groups)
		groups = slices.Compact(groups)
		id := fmt.Sprint(groups)
		if seen[id] == nil {
			seen[id] = &Kind{Groups: groups}
		}
		seen[id].Requests += e.requests
	}
	out := make([]Kind, 0, len(seen))
	for _, k := range seen {
		out = append(out, *k)
	}
	slices.SortFunc(out, func(x, y Kind) int {
		return cmp.Or(cmp.Compare(y.Requests, x.Requests), slices.Compare(x.Groups, y.Groups))
	})
	return out[:min(len(out), maxKinds)]
}
