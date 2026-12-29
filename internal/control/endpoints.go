package control

import (
	"context"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

// schemasSince is the first version whose hosts can receive schemas.
const schemasSince = "0.1.6"

// checkSchemas refuses schemas while a host cannot receive them: its proxy would only say that a file is missing.
func (c *Controller) checkSchemas(ctx context.Context, cfg *model.Config) error {
	for _, s := range cfg.Sites {
		if !s.Enabled || s.WAF.Mode == model.WAFOff || len(waf.Schemas(cfg.EndpointList(s.WAF.EndpointsID))) == 0 {
			continue
		}
		old, err := c.fleet.Older(ctx, schemasSince)
		if err != nil || len(old) == 0 {
			return err
		}
		return model.Problems{{Kind: "sites", ID: s.ID, Field: "waf", Message: s.Name + ": its list of endpoints has schemas, which need F12 " + schemasSince +
			" on every host; update " + strings.Join(old, ", ") + " first"}}
	}
	return nil
}
