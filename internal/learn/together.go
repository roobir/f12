package learn

// Many addresses that are one endpoint.

import (
	"cmp"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/waf"
)

// together joins pages that differ in one part only, when there are many of them: that part is a name.
func together(pages []Page) []Page {
	slices.SortFunc(pages, func(a, b Page) int { return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method)) })
	for {
		groups := map[string][]int{}
		for i, p := range pages {
			parts := strings.Split(p.Path[1:], "/")
			for at := range parts {
				if parts[at] == "" || parts[at] == "*" || strings.HasPrefix(parts[at], "{") {
					continue
				}
				other := slices.Clone(parts)
				other[at] = aName
				key := p.Method + " /" + strings.Join(other, "/")
				groups[key] = append(groups[key], i)
			}
		}
		best := ""
		for key, members := range groups {
			if len(members) >= alike && (best == "" || len(members) > len(groups[best]) || len(members) == len(groups[best]) && key < best) {
				best = key
			}
		}
		if best == "" {
			return sameAddress(pages)
		}
		method, path, _ := strings.Cut(best, " ")
		one := Page{Path: path, Method: method, Fields: map[string]*Field{}}
		for _, i := range groups[best] {
			one.join(pages[i])
		}
		rest := []Page{}
		for i, p := range pages {
			if !slices.Contains(groups[best], i) && (p.Path != path || p.Method != method) {
				rest = append(rest, p)
			} else if p.Path == path && p.Method == method {
				one.join(p)
			}
		}
		pages = append(rest, one) //nolint:gocritic // rest was made here
	}
}

// sameAddress joins pages of which one part was seen as a number, and another time as a text. A list can only have one of them.
func sameAddress(pages []Page) []Page {
	out, at := []Page{}, map[string]int{}
	for _, p := range pages {
		key := p.Method + " " + waf.Shape(p.Path)
		i, seen := at[key]
		if !seen {
			at[key] = len(out)
			out = append(out, p)
			continue
		}
		have, parts := strings.Split(out[i].Path, "/"), strings.Split(p.Path, "/")
		for n := range have {
			if have[n] != parts[n] {
				have[n] = aName
			}
		}
		one := Page{Path: strings.Join(have, "/"), Method: p.Method, Fields: map[string]*Field{}}
		one.join(out[i])
		one.join(p)
		out[i] = one
	}
	return out
}

func (p *Page) join(o Page) {
	p.Unnamed.add(o.Unnamed)
	p.Unsized = p.Unsized || o.Unsized
	p.Requests, p.Last, p.Bytes = p.Requests+o.Requests, max(p.Last, o.Last), max(p.Bytes, o.Bytes)
	for _, t := range o.Types {
		if !slices.Contains(p.Types, t) {
			p.Types = append(p.Types, t)
		}
	}
	for key, f := range o.Fields {
		have := p.Fields[key]
		if have == nil {
			x := *f
			p.Fields[key] = &x
			continue
		}
		have.Requests, have.Length = have.Requests+f.Requests, max(have.Length, f.Length)
		if have.Some && f.Some {
			have.Kinds = slices.DeleteFunc(slices.Clone(have.Kinds), func(k string) bool { return !slices.Contains(f.Kinds, k) })
		} else if f.Some {
			have.Some, have.Kinds = true, f.Kinds
		}
	}
}
