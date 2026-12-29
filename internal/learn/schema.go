package learn

// Schemas for JSON, from the names and kinds of its fields.

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// node is a part of a JSON document.
type node struct {
	children map[string]*node
	field    *Field
}

// schemaOf puts fields such as json.items.*.price back into their document.
func schemaOf(fields []*Field, requests int, open bool) json.RawMessage {
	schema := any(nodes(fields).schema(requests))
	if open {
		schema = again(schema)
		unlock(schema)
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		return nil // cannot happen with maps of texts
	}
	return raw
}

func nodes(fields []*Field) *node {
	root := &node{children: map[string]*node{}}
	for _, f := range fields {
		at := root
		for part := range strings.SplitSeq(strings.TrimPrefix(f.Name, "json."), ".") {
			if at.children == nil {
				at.children = map[string]*node{}
			}
			if at.children[part] == nil {
				at.children[part] = &node{}
			}
			at = at.children[part]
		}
		at.field = f
	}
	return root
}

func (n *node) schema(requests int) map[string]any {
	list := n.children[anIndex]
	if n.children[aKey] != nil || list != nil && len(n.children) > 1 {
		return map[string]any{} // it can be a list or not, so anything is possible
	}
	if list != nil {
		return map[string]any{"type": []string{"array", "null"}, "items": list.schema(0)}
	}
	if len(n.children) > 0 {
		properties, required := map[string]any{}, []string{}
		for name, c := range n.children {
			properties[name] = c.schema(0)
			if requests >= enough && c.field != nil && c.field.Requests >= requests && len(c.children) == 0 {
				required = append(required, name)
			}
		}
		out := map[string]any{"type": []string{"object", "null"}, "properties": properties, "additionalProperties": false}
		if requests > 0 {
			out["type"] = "object"
		}
		if len(required) > 0 {
			slices.Sort(required)
			out["required"] = required
		}
		return out
	}
	return n.field.schema()
}

// schema allows a number also as a text and the other way round: the filter cannot tell 12 from "12".
func (f *Field) schema() map[string]any {
	if f == nil || !f.Some {
		return map[string]any{} // always empty, so anything is possible
	}
	t := f.typed()
	switch t {
	case model.TypeWhole, model.TypeNumber:
		return map[string]any{"type": []string{"number", "string", "null"}, "pattern": "^(?:" + model.ParameterTypes[t] + ")?$"}
	case model.TypeYesNo:
		return map[string]any{"type": []string{"boolean", "string", "null"}, "pattern": "^(?:true|false|0|1)?$"}
	case model.TypeText, model.TypeBase64:
		out := map[string]any{"type": []string{"string", "null"}}
		if n := f.longest(); n != nil && t == model.TypeText {
			out["maxLength"] = *n
		}
		return out
	default:
		return map[string]any{"type": []string{"string", "null"}, "pattern": "^(?:" + model.ParameterTypes[t] + ")?$"}
	}
}
