package compile

import (
	luav3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/lua/v3"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/plugins/script"
)

// siteScripts is the program with the scripts of a site.
func (c *compiler) siteScripts(s model.Site) *luav3.LuaPerRoute {
	sources := []script.Source{}
	for _, id := range s.ScriptIDs {
		own := c.scripts[id]
		sources = append(sources, script.Source{Name: own.Name, Text: own.Source, Refuse: own.Refuse})
	}
	return &luav3.LuaPerRoute{Override: &luav3.LuaPerRoute_SourceCode{SourceCode: inline(script.Join(sources))}}
}
