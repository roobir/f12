package waf

// What the module in Envoy and the other files of this package need.

import (
	"encoding/json"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
	"github.com/roobir/f12/internal/schemas"
)

// ModuleConfig is what the module in Envoy reads.
func ModuleConfig(directives string) (string, error) {
	raw, err := json.Marshal(map[string]any{"mode": "REQUEST_ONLY", "request_uri_path_only": true, "directives": []string{directives}})
	return string(raw), err
}

// endpoints returns the list of a site. Rules on trial do without it, as it would report everything twice.
func (f Filter) endpoints(s model.Site) *model.EndpointList {
	if f.Config == nil || f.Trial || s.WAF.EndpointsID == "" {
		return nil
	}
	return f.Config.EndpointList(s.WAF.EndpointsID)
}

// record returns the rules that write down what a site is asked for. The rules in use do it, so one filter is enough.
func (f Filter) record(s model.Site) string {
	if f.Trial {
		return ""
	}
	return record(s.WAF.RecordFrom)
}

// Schemas returns the files that the filter needs for a list of endpoints.
func Schemas(l *model.EndpointList) map[string][]byte {
	out := map[string][]byte{}
	if l != nil {
		for _, e := range l.Endpoints {
			if e.Body != nil && e.Body.Schema != "" {
				raw := l.Schemas[e.Body.Schema]
				out[schemas.Name(raw)] = raw
			}
		}
	}
	return out
}

// app returns what appSetup needs.
func (f Filter) app(s model.Site) (*model.App, *patch.Catalogue) {
	c, known := f.Config, f.Known
	if c == nil {
		c = &model.Config{}
	}
	if known == nil {
		known = patch.BuiltIn()
	}
	return c.App(s.WAF.App), known
}
