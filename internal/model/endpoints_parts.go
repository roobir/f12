package model

// Paths and schemas of endpoints.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func validEndpointPath(path string) bool {
	if !strings.HasPrefix(path, "/") || len(path) > 500 || strings.Contains(path, "%{") {
		return false
	}
	parts, names := strings.Split(path[1:], "/"), pathNames(path)
	for i, p := range parts {
		end := i == len(parts)-1 && (p == "" || p == "*")
		if p == "." || p == ".." || !endpointPart.MatchString(p) && !end {
			return false
		}
	}
	slices.Sort(names)
	return len(slices.Compact(slices.Clone(names))) == len(names) && !strings.Contains(path, "}{")
}

// EndpointPath reports whether an endpoint can have this path.
func EndpointPath(path string) bool { return validEndpointPath(path) }

// EndpointProblems returns what is wrong with the lists of endpoints alone.
func (c *Config) EndpointProblems() (out Problems) {
	for _, l := range c.Endpoints {
		l.validate(checker{"endpoints", l.ID, l.Name, &out})
	}
	return out
}

// ParameterName reports whether a parameter can have this name.
func ParameterName(name string) bool { return parameterName.MatchString(name) }

// ContentType reports whether this is a type such as application/json.
func ContentType(t string) bool { return bodyType.MatchString(t) }

// pathNames lists the {names} in a path.
func pathNames(path string) (out []string) {
	for _, m := range endpointName.FindAllStringSubmatch(path, -1) {
		out = append(out, m[1])
	}
	return out
}

// completeSchema refuses references to anything outside. The filter would fetch them.
func completeSchema(raw json.RawMessage) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return fmt.Errorf("this is not JSON: %w", err)
	}
	if _, object := v.(map[string]any); !object {
		return fmt.Errorf("a schema has to be an object")
	}
	return onlyLocal(v)
}

func onlyLocal(v any) error {
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			if err := onlyLocal(x); err != nil {
				return err
			}
		}
	case map[string]any:
		for key, x := range v {
			ref, text := x.(string)
			if text && slices.Contains([]string{"$ref", "$dynamicRef"}, key) && !strings.HasPrefix(ref, "#") ||
				text && slices.Contains([]string{"$id", "$schema", "$anchor", "$dynamicAnchor", "$vocabulary"}, key) {
				return fmt.Errorf("%s %q is not possible here; a schema has to be complete in itself", key, ref)
			}
			if err := onlyLocal(x); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w SiteWAF) validateEndpoints(k checker, lists map[string]bool) {
	if w.Mode == WAFOff {
		return // the choices stay for when the filter is on again, and do nothing until then
	}
	if w.EndpointsID != "" {
		k.check(lists[w.EndpointsID], "endpointsId", "the list of endpoints no longer exists")
		k.check(w.Endpoints == PatchWatch || w.Endpoints == PatchBlock, "endpointsId", "choose what happens to requests that are not in the list of endpoints")
	}
	k.check(len(w.RecordFrom) <= 50, "recordFrom", "suggesting endpoints works with 50 networks")
	checkCIDRs(k, "recordFrom", w.RecordFrom)
}
