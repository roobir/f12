package compile

// Encrypted persistence cookies; see package persistence.

import (
	"errors"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	luav3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/lua/v3"
	hcmv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/plugins/persistence"
)

func (c *compiler) sealing() *hcmv3.HttpFilter {
	return c.httpFilter(filterSeal, &luav3.Lua{DefaultSourceCode: inline("-- inactive"), ClearRouteCache: boolean(false),
		SourceCodes: map[string]*corev3.DataSource{"seal": inline(persistence.Script)}})
}

// sealed also covers a canary that wants it: the cookie of the main pool holds the address of either.
func (c *compiler) sealed(r model.Rule) bool {
	canary := c.pools[r.CanaryPoolID]
	return c.pools[r.PoolID].Persistence.Encrypted || r.CanaryPercent > 0 && canary.Persistence.Encrypted
}

func (c *compiler) sealFilter(p model.Pool) *anypb.Any {
	if len(c.CookieKey) == 0 && c.err == nil {
		c.err = errors.New("there is no key for encrypted persistence cookies")
	}
	hide, prove := persistence.Keys(c.CookieKey, p.Persistence.CookieName)
	own := &structpb.Struct{Fields: map[string]*structpb.Value{"name": structpb.NewStringValue(p.Persistence.CookieName),
		"hide": structpb.NewStringValue(hide), "prove": structpb.NewStringValue(prove)}}
	return c.pack(&luav3.LuaPerRoute{Override: &luav3.LuaPerRoute_Name{Name: "seal"}, FilterContext: own})
}
