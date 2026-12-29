package compile

// The attack filter: Coraza in a dynamic module, idle until a site switches it on.

import (
	"maps"

	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	modulesv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/dynamic_modules/v3"
	modulefilterv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/dynamic_modules/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf"
)

const (
	moduleName   = "f12waf"     // libf12waf.so
	moduleFilter = "coraza-waf" // registered by the module
)

// module names the file in the image. It stays loaded, because a Go runtime cannot be unloaded.
func module() *modulesv3.DynamicModuleConfig {
	return &modulesv3.DynamicModuleConfig{Name: moduleName, DoNotClose: true}
}

// wafFilters returns the places of both filters, or nothing where F12 runs without the module. The
// one for a trial is there all the time, because adding it later would end open connections. It
// comes first, so it also sees what the other one blocks.
func (c *compiler) wafFilters() []*hcmv3.HttpFilter {
	if !c.WAF.Available() {
		return nil
	}
	idle := &modulefilterv3.DynamicModuleFilter{DynamicModuleConfig: module(), FilterName: moduleFilter}
	return []*hcmv3.HttpFilter{c.httpFilter(filterTrial, idle), c.httpFilter(filterWAF, idle)}
}

// wafRoutes switches the filters of one site on.
func (c *compiler) wafRoutes(s model.Site, out map[string]*anypb.Any) {
	for _, f := range c.WAF.Filters(c.Config) {
		name := filterWAF
		if f.Trial && s.WAF.Mode == model.WAFPatches {
			continue // it uses none of the rules on trial
		}
		if f.Trial {
			name = filterTrial
		}
		out[name] = c.wafRoute(s, f)
	}
}

func (c *compiler) wafRoute(s model.Site, f waf.Filter) *anypb.Any {
	config, err := waf.ModuleConfig(waf.Directives(s, c.Config.WAFProfile(s.WAF.ProfileID), f))
	if err != nil && c.err == nil {
		c.err = err
	}
	return c.pack(&modulefilterv3.DynamicModuleFilterPerRoute{DynamicModuleConfig: module(), FilterName: moduleFilter,
		FilterConfig: c.pack(wrapperspb.String(config))})
}

// packs lists the rules that a host needs for these settings.
func (c *compiler) packs() []rulepack.Ref {
	for _, s := range c.Config.Sites {
		if s.Enabled && s.WAF.Mode != model.WAFOff && s.WAF.Mode != model.WAFPatches && c.WAF.Available() {
			out := []rulepack.Ref{}
			for _, f := range c.WAF.Filters(c.Config) {
				out = append(out, f.Rules.Ref)
			}
			return out
		}
	}
	return nil
}

// schemas lists the JSON Schemas that the sites use.
func (c *compiler) schemas() map[string][]byte {
	out := map[string][]byte{}
	for _, s := range c.Config.Sites {
		if s.Enabled && s.WAF.Mode != model.WAFOff && c.WAF.Available() {
			maps.Copy(out, waf.Schemas(c.Config.EndpointList(s.WAF.EndpointsID)))
		}
	}
	return out
}
