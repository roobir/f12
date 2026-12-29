package learn

// Reading what the filter writes down about one request, see record.go in the package waf.

import (
	"strconv"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

func whole(size string) (int64, bool) {
	n, err := strconv.ParseInt(size, 10, 64)
	return n, err == nil
}

// read takes entries such as ARGS_GET:page~2; apart. All names come first with their lengths, and then the kinds of values. A long
// text ends somewhere in the middle of an entry.
func read(text string) *Shape {
	s, at, kinds := &Shape{}, map[string]int{}, false
	entries := strings.Split(text, ";")
	cut := len(text) >= waf.MaxShape || entries[len(entries)-1] != ""
	for _, entry := range entries[:len(entries)-1] {
		if entry == "" {
			continue
		}
		i := strings.LastIndexByte(entry, '~')
		if i < 0 { // a part of a name with a semicolon in it
			s.unnamed(entry)
			continue
		}
		where, what := strings.TrimPrefix(entry[:i], "MATCHED_VARS:"), entry[i+1:]
		collection, name, _ := strings.Cut(where, ":")
		n, err := strconv.Atoi(what)
		kinds = kinds || err != nil && collection != "FILES"
		v, seen := at[where]
		if !seen {
			if !model.ParameterName(name) || collection != "ARGS_GET" && collection != "ARGS_POST" && collection != "FILES" {
				s.unnamed(where)
				continue
			}
			x := Value{Name: name, File: collection == "FILES"}
			if collection == "ARGS_GET" {
				x.In = model.InQuery
			}
			v, at[where] = len(s.Values), len(s.Values)
			s.Values = append(s.Values, x)
		}
		if err == nil {
			s.Values[v].Length = max(s.Values[v].Length, n)
		} else if t := typeOf(what); t != "" {
			s.Values[v].Kinds = append(s.Values[v].Kinds, t)
		}
	}
	if cut && !kinds {
		s.Unnamed.Body = true
		// Parameters of the address come before the content.
		s.Unnamed.Query = s.Unnamed.Query || len(s.Values) == 0 || s.Values[len(s.Values)-1].In == model.InQuery
	}
	s.positions()
	return s
}

// unnamed remembers that a name was not one that F12 can use.
func (s *Shape) unnamed(where string) {
	switch collection, _, _ := strings.Cut(where, ":"); collection {
	case "ARGS_GET":
		s.Unnamed.Query = true
	case "ARGS_POST", "FILES":
		s.Unnamed.Body = true
	default:
		s.Unnamed = Unnamed{true, true}
	}
}

// Parts of the name of a field in JSON that stand for many.
const (
	anIndex = "*" // the position in a list
	aKey    = "#" // a number that looks like the name of a field, such as the ID of an order
)

// positions replaces numbers in the names of JSON fields. A list always has a first entry, so numbers without a 0 are names.
func (s *Shape) positions() {
	first := map[string]bool{}
	for _, v := range s.Values {
		parts := strings.Split(v.Name, ".")
		for i, p := range parts {
			if p == "0" {
				first[strings.Join(parts[:i], ".")] = true
			}
		}
	}
	for n := range s.Values {
		v := &s.Values[n]
		parts := strings.Split(v.Name, ".")
		if v.In != "" || v.File || parts[0] != "json" {
			continue
		}
		out := make([]string, len(parts))
		for i, p := range parts {
			switch {
			case !number.MatchString(p):
				out[i] = p
			case first[strings.Join(parts[:i], ".")]:
				out[i] = anIndex
			default:
				out[i] = aKey
			}
		}
		v.Name = strings.Join(out, ".")
	}
}
