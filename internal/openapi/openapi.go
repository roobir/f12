package openapi

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// Result is a list of endpoints, and what the reader has to know about it.
type Result struct {
	List  model.EndpointList `json:"list"`
	Notes []string           `json:"notes"`
}

var (
	operations = []string{"get", "put", "post", "delete", "options", "head", "patch"}
	inBraces   = regexp.MustCompile(`\{([^}]*)\}`)
)

// Read makes a list of a description. Its endpoints start in learning.
func Read(raw []byte) (*Result, error) {
	d, err := open(raw)
	if err != nil {
		return nil, err
	}
	info := sub(d.root, "info")
	out := model.EndpointList{Name: strings.TrimSpace(text(info, "title") + " " + text(info, "version")), Schemas: map[string]rawJSON{}}
	base, paths := d.base(), sub(d.root, "paths")
	if n := d.operations(paths); n > model.MaxEndpoints {
		return nil, fmt.Errorf("the file describes %d operations, and a list can have %d; keep only the ones that visitors need", n, model.MaxEndpoints)
	}
	for _, path := range sorted(paths) {
		item := d.follow(paths[path])
		for _, method := range operations {
			if op, is := item[method].(object); is {
				if e, ok := d.endpoint(base+path, strings.ToUpper(method), item, op, out.Schemas); ok {
					out.Endpoints = append(out.Endpoints, e)
				}
			}
		}
	}
	if len(out.Endpoints) == 0 {
		return nil, errors.New("the file describes no addresses")
	}
	if problems := (&model.Config{Endpoints: []model.EndpointList{withID(out)}}).EndpointProblems(); len(problems) > 0 {
		d.note("some of it has to be corrected before it can be saved: %s", problems[0].Message)
	}
	return &Result{out, append([]string{}, d.notes...)}, nil
}

// operations counts first, because reading each of them takes time.
func (d *document) operations(paths object) (n int) {
	for _, path := range paths {
		item := d.follow(path)
		for _, method := range operations {
			if _, is := item[method].(object); is {
				n++
			}
		}
	}
	return n
}

func withID(l model.EndpointList) model.EndpointList {
	l.ID, l.Name = "x", "The list"
	return l
}

func (d *document) endpoint(path, method string, item, op object, schemas map[string]rawJSON) (model.Endpoint, bool) {
	names := map[string]string{}
	path = inBraces.ReplaceAllStringFunc(path, func(x string) string {
		name := notInName.ReplaceAllString(x[1:len(x)-1], "_")
		name = strings.ReplaceAll(name, ".", "_")
		if name == "" || name[0] >= '0' && name[0] <= '9' || name[0] == '-' {
			name = "p" + name
		}
		names[x[1:len(x)-1]] = name
		return "{" + name + "}"
	})
	where := method + " " + path
	if !model.EndpointPath(path) {
		d.note("%s is left out, as its path has something that F12 cannot use", where)
		return model.Endpoint{}, false
	}
	about := text(op, "summary")
	if r := []rune(about); len(r) > 200 {
		about = string(r[:200])
	}
	e := model.Endpoint{Path: path, Methods: []string{method}, About: about, Learning: true}
	fields, body := d.values(&e, item, op, names)
	d.keys(op, &e)
	if len(e.Parameters) > model.MaxParameters {
		e.Parameters, e.AnyParameter = e.Parameters[:model.MaxParameters], true
		d.note("%s has more than %d parameters; the others are allowed without a check", where, model.MaxParameters)
	}
	if d.old {
		d.oldBody(&e, op, body, fields, schemas)
	} else if request := d.follow(op["requestBody"]); request != nil {
		d.body(&e, request, schemas)
	}
	return e, true
}
