package control

// CrowdSec in the running settings.

import (
	"context"
	"errors"

	"github.com/roobir/f12/internal/crowdsec"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

var errNoKey = errors.New("an administrator has to enter the key for CrowdSec, also after its address changed")

// CrowdSec returns the server that the running settings name, or nil if CrowdSec is off.
func (c *Controller) CrowdSec(ctx context.Context) (*crowdsec.Server, error) {
	active, _ := c.Active()
	if active == nil {
		return nil, nil
	}
	return c.crowdSec(ctx, active.Config)
}

func (c *Controller) crowdSec(ctx context.Context, cfg *model.Config) (*crowdsec.Server, error) {
	on := cfg.Settings.CrowdSec
	if !on.On() {
		return nil, nil
	}
	key, err := c.store.CrowdSecKey(ctx, on.URL)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errNoKey
	} else if err != nil {
		return nil, err
	}
	return &crowdsec.Server{URL: on.URL, CAPEM: on.CAPEM, Key: string(key)}, nil
}

// checkCrowdSec refuses to publish a promise that nothing keeps. That the server does not answer is
// no reason to refuse, or an outage there would stop all changes here.
func (c *Controller) checkCrowdSec(ctx context.Context, cfg *model.Config) error {
	_, err := c.crowdSec(ctx, cfg)
	if errors.Is(err, errNoKey) {
		return model.Problems{{Kind: "settings", ID: store.SettingsID, Field: "crowdSec.key", Message: "CrowdSec: " + err.Error()}}
	}
	return err
}
