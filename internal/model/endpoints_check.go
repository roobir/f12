package model

// Validation of endpoints. Everything here becomes part of firewall directives, so these expressions leave no way to end one.

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// Limits keep the filter fast, and its rules within their numbers.
const (
	MaxEndpoints   = 500
	MaxParameters  = 30
	maxValues      = 100
	MaxSchemas     = 200
	MaxSchemaBytes = 256 << 10
	maxBodyLimitKB = 10 << 20
)

var (
	endpointPart  = regexp.MustCompile(`^(?:[A-Za-z0-9_.~!$&()+=:@,;'-]|\{[A-Za-z_][A-Za-z0-9_-]{0,63}\})+$`)
	endpointName  = regexp.MustCompile(`\{([^}]+)\}`)
	parameterName = regexp.MustCompile(`^[A-Za-z0-9_.$@:~-][A-Za-z0-9_.$@:~\[\]-]{0,127}$`)
	bodyType      = regexp.MustCompile(`^(?:\*|[a-z0-9][a-z0-9!#&^_.+-]{0,100})/(?:\*|[a-z0-9][a-z0-9!#&^_.+-]{0,100})$`)
	schemaName    = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
)

func (l EndpointList) validate(k checker) {
	k.check(strings.TrimSpace(l.Name) != "", "name", "enter a name")
	k.check(len(l.Endpoints) <= MaxEndpoints, "endpoints", "a list can have %d endpoints; use * for parts of the app that need no detail", MaxEndpoints)
	k.check(len(l.Schemas) <= MaxSchemas, "schemas", "a list can have %d schemas", MaxSchemas)
	for name, raw := range l.Schemas {
		k.check(schemaName.MatchString(name), "schemas", "%q cannot be the name of a schema", name)
		k.check(len(raw) <= MaxSchemaBytes, "schemas", "the schema %s is larger than %d KB", name, MaxSchemaBytes>>10)
		if err := completeSchema(raw); err != nil {
			k.bad("schemas", "schema %s: %s", name, err)
		}
	}
	seen := map[string]bool{}
	for _, e := range l.Endpoints {
		e.validate(k, l.Schemas)
		for _, m := range e.Methods {
			at := m + " " + endpointName.ReplaceAllString(strings.TrimSuffix(e.Path, "/"), "{}")
			k.check(!seen[at], "endpoints", "%s %s is in the list twice", m, e.Path)
			seen[at] = true
		}
	}
}

func (e Endpoint) validate(k checker, schemas map[string]json.RawMessage) {
	where := e.Path + ": "
	if !validEndpointPath(e.Path) {
		k.bad("endpoints", "%q is not a path such as /users/{id}/files or /static/*", e.Path)
		return
	}
	k.check(len(e.Methods) > 0, "endpoints", "%schoose at least one method", where)
	for _, m := range e.Methods {
		k.check(appMethod.MatchString(m) && m != "TRACE" && m != "CONNECT", "endpoints", "%s%q cannot be allowed as a method", where, m)
	}
	k.check(e.Level >= 0 && e.Level <= 4, "endpoints", "%schoose a filter level from 1 to 4", where)
	k.check(len(e.RulesOff) <= maxEntries, "endpoints", "%sat most %d rules can be off", where, maxEntries)
	for _, id := range e.RulesOff {
		k.check(Excludable(id), "endpoints", "%srule %d cannot be switched off", where, id)
	}
	k.check(len(e.Parameters) <= MaxParameters, "endpoints", "%sat most %d parameters", where, MaxParameters)
	inPath, names, patterns := pathNames(e.Path), map[string]bool{}, 0
	for _, p := range e.Parameters {
		k.check(slices.Contains([]string{InPath, InQuery, InHeader, InCookie}, p.In), "endpoints", "%ssay where the parameter %s is", where, p.Name)
		k.check(p.In != InPath || slices.Contains(inPath, p.Name), "endpoints", "%sthe path has no {%s}", where, p.Name)
		k.check(!names[p.In+p.Name], "endpoints", "%sthe parameter %s is there twice", where, p.Name)
		k.check(p.Type != TypeFile, "endpoints", "%sonly a form can have a file", where)
		names[p.In+p.Name] = true
		if p.validate(k, where); p.In == InPath && p.Pattern != "" {
			patterns++
		}
	}
	k.check(patterns <= 9, "endpoints", "%sat most 9 parts of a path can have a pattern", where)
	if e.Body != nil {
		e.Body.validate(k, where, schemas)
	}
}

func (b Body) validate(k checker, where string, schemas map[string]json.RawMessage) {
	k.check(len(b.Types) > 0 && len(b.Types) <= maxEntries, "endpoints", "%senter the types that the body can have, such as application/json", where)
	for _, t := range b.Types {
		k.check(bodyType.MatchString(t), "endpoints", "%s%q is not a content type such as application/json", where, t)
	}
	k.check(b.MaxKB >= 0 && b.MaxKB <= maxBodyLimitKB, "endpoints", "%sthe size of a body can be up to %d GB", where, maxBodyLimitKB>>20)
	k.check(b.Schema == "" || schemas[b.Schema] != nil, "endpoints", "%sthere is no schema %q", where, b.Schema)
	k.check(len(b.Fields) <= MaxParameters && len(b.Base64) <= maxEntries, "endpoints", "%sat most %d fields", where, MaxParameters)
	names := map[string]bool{}
	for _, f := range b.Fields {
		k.check(f.In == "" && !names[f.Name], "endpoints", "%sthe field %s is there twice", where, f.Name)
		names[f.Name] = true
		f.validate(k, where)
	}
	for _, f := range b.Base64 {
		k.check(strings.HasPrefix(f, "json.") && appField.MatchString(f), "endpoints", "%s%q is not a field of JSON such as json.file", where, f)
	}
}

func (p Parameter) validate(k checker, where string) {
	where += "parameter " + p.Name + ": "
	_, known := ParameterTypes[p.Type]
	k.check(parameterName.MatchString(p.Name), "endpoints", "%sthis name cannot be used", where)
	k.check(known || p.Type == TypeFile, "endpoints", "%sunknown type %q", where, p.Type)
	limits := p.Type == TypeText || p.Type == TypeWhole || p.Type == TypeBase64
	k.check(limits || p.Min == nil && p.Max == nil, "endpoints", "%sonly a text or a whole number has a smallest and largest value", where)
	k.check(p.In != InPath || p.Min == nil && p.Max == nil, "endpoints", "%suse a pattern to limit a part of the path", where)
	k.check(p.Min == nil || p.Max == nil || *p.Min <= *p.Max, "endpoints", "%sthe smallest value is larger than the largest", where)
	k.check(p.Type == TypeWhole || (p.Min == nil || *p.Min >= 0) && (p.Max == nil || *p.Max >= 0 && *p.Max < 1<<30), "endpoints", "%sa length cannot be that", where)
	k.check(p.Pattern == "" || safeExpression(p.Pattern), "endpoints", "%s%q cannot be used as an expression", where, p.Pattern)
	k.check(len(p.Values) <= maxValues, "endpoints", "%sat most %d values", where, maxValues)
	for _, v := range p.Values {
		k.check(len(v) <= 200 && !strings.ContainsAny(v, "\"\x00\r\n") && !strings.Contains(v, "%{"), "endpoints", "%sthe value %q cannot be used", where, v)
	}
}
