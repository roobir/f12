package learn

// Making the schema of an endpoint wide enough for what was seen. It only follows what it understands: where a schema has choices
// or an expression for names, F12 cannot say what is missing.

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

type object = map[string]any

// widen returns the schema with the fields that it refuses. open says that some fields are not known by name.
func widen(raw json.RawMessage, fields []*Field, open bool) (json.RawMessage, bool) {
	var root object
	if json.Unmarshal(raw, &root) != nil {
		return raw, false
	}
	changed := open && unlock(root)
	for _, f := range fields {
		changed = admit(root, f) || changed
	}
	if !changed {
		return raw, false
	}
	out, err := json.Marshal(root)
	if err != nil {
		return raw, false // cannot happen, it came from JSON
	}
	return out, true
}

// unlock allows fields with other names, here and in everything below.
func unlock(at any) (changed bool) {
	switch v := at.(type) {
	case []any:
		for _, x := range v {
			changed = unlock(x) || changed
		}
	case object:
		for key, x := range v {
			if key == "additionalProperties" && x == false {
				delete(v, key)
				changed = true
				continue
			}
			changed = unlock(x) || changed
		}
	}
	return changed
}

// admit adds one field where it is missing, and room for its value.
func admit(root object, f *Field) bool {
	at, parts := root, strings.Split(strings.TrimPrefix(f.Name, "json."), ".")
	for i, part := range parts {
		if at = plain(root, at); at == nil {
			return false
		}
		if part == anIndex || part == aKey {
			at, _ = at[map[string]string{anIndex: "items", aKey: "additionalProperties"}[part]].(object)
			continue
		}
		properties, _ := at["properties"].(object)
		if next, is := properties[part].(object); is {
			at = next
			continue
		}
		if _, is := properties[part]; is || at["additionalProperties"] != false {
			return false // anything is fine there
		}
		if properties == nil {
			properties = object{}
			at["properties"] = properties
		}
		rest := *f
		rest.Name = strings.Join(parts[i:], ".")
		properties[part] = nodes([]*Field{&rest}).children[part].schema(0)
		// It has to look like the rest, which came from JSON.
		properties[part] = again(properties[part])
		return true
	}
	return room(plain(root, at), f)
}

// plain follows references, and returns nil for a schema that says more than what stands in it.
func plain(root, at object) object {
	for range 20 {
		ref, is := at["$ref"].(string)
		if !is {
			break
		}
		name, local := strings.CutPrefix(ref, "#/$defs/")
		defs, _ := root["$defs"].(object)
		next, _ := defs[name].(object)
		if _, also := at["$defs"]; !local || len(at) > 2 || len(at) == 2 && !also {
			return nil
		}
		at = next
	}
	for _, key := range []string{"$ref", "allOf", "anyOf", "oneOf", "not", "if", "patternProperties", "propertyNames", "unevaluatedProperties", "dependentSchemas"} {
		if _, is := at[key]; is {
			return nil
		}
	}
	return at
}

// room makes a limit larger, and changes a type that F12 itself chose when it had seen less.
func room(at object, f *Field) bool {
	if at == nil || !f.Some {
		return false
	}
	if most, is := at["maxLength"].(float64); is && float64(f.Length) > most {
		delete(at, "maxLength")
		if n := f.longest(); n != nil {
			at["maxLength"] = float64(*n)
		}
		return true
	}
	for t := range model.ParameterTypes {
		learned := (&Field{Some: true, Kinds: []string{t}}).schema()
		if t == model.TypeText || t == model.TypeBase64 || slices.Contains(f.Kinds, t) || !reflect.DeepEqual(again(learned), any(at)) {
			continue
		}
		clear(at)
		for key, x := range again(f.schema()).(object) {
			at[key] = x
		}
		return true
	}
	return false
}

// again returns a schema as it is after it was read from JSON.
func again(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal(raw, &out) != nil {
		return v
	}
	return out
}
