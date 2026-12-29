package waf

// What the module in Envoy and the other files of this package need.

import (
	"encoding/json"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/patch"
)

// ModuleConfig is what the module in Envoy reads.
func ModuleConfig(directives string) (string, error) {
	raw, err := json.Marshal(map[string]any{"mode": "REQUEST_ONLY", "request_uri_path_only": true, "directives": []string{directives}})
	return string(raw), err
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
