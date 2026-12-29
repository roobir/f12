package openapi

// Ready-made lists for well-known apps.

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/roobir/f12/internal/model"
)

//go:embed known.txt
var known string

var typedPart = regexp.MustCompile(`\{([^}:]+):([^}]+)\}`)

// Known returns a list for each app; its ID is that of the app in model.BuiltInApps.
var Known = sync.OnceValue(func() []model.EndpointList {
	var out []model.EndpointList
	for line := range strings.Lines(known) {
		line = strings.TrimSpace(line)
		if id, name, is := strings.Cut(strings.TrimPrefix(line, "= "), " "); is && strings.HasPrefix(line, "= ") {
			out = append(out, model.EndpointList{ID: id, Name: name})
			continue
		}
		if line == "" || line[0] == '#' {
			continue
		}
		e, err := knownEndpoint(line)
		if err != nil {
			panic(err) // it is part of the program, and tests read it
		}
		l := &out[len(out)-1]
		l.Endpoints = append(l.Endpoints, e)
	}
	return out
})

func knownEndpoint(line string) (model.Endpoint, error) {
	f := strings.Fields(line)
	if len(f) < 2 {
		return model.Endpoint{}, fmt.Errorf("%q has no path", line)
	}
	e := model.Endpoint{Methods: strings.Split(f[0], ","), AnyParameter: true, Learning: true}
	e.Path = typedPart.ReplaceAllStringFunc(f[1], func(x string) string {
		m := typedPart.FindStringSubmatch(x)
		e.Parameters = append(e.Parameters, model.Parameter{Name: m[1], In: model.InPath, Type: m[2]})
		return "{" + m[1] + "}"
	})
	for _, kind := range f[2:] {
		if e.Body == nil {
			e.Body = &model.Body{AnyField: true}
		}
		switch kind {
		case "json":
			e.Body.Types = append(e.Body.Types, "application/json")
		case "form":
			e.Body.Types = append(e.Body.Types, "application/x-www-form-urlencoded", "multipart/form-data")
		case "any":
			e.Body.Types = append(e.Body.Types, "*/*")
		default:
			e.Body.Types = append(e.Body.Types, kind)
		}
	}
	return e, nil
}
