package watch

// News: what changed since the last look, and is no problem. Every look compares one picture with the one
// before, so an entry is written no matter who or what caused the change.

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

// Codes of news. They are as stable as those of problems.
const (
	Started        = "F12_STARTED"
	Updated        = "F12_UPDATED"
	NewVersion     = "F12_NEW_VERSION"
	UpdateKept     = "F12_UPDATE_KEPT"
	UpdateUndone   = "F12_UPDATE_UNDONE"
	HostActive     = "HOST_ACTIVE"        // took over a shared address
	HostHolds      = "HOST_HOLDS_ADDRESS" // had it when F12 first looked
	HostOut        = "HOST_OUT_OF_SERVICE"
	HostBack       = "HOST_BACK_IN_SERVICE"
	HostRestarted  = "HOST_RESTARTED"
	HostUpdated    = "HOST_UPDATED"
	Published      = "SETTINGS_PUBLISHED"
	SiteFilter     = "SITE_FILTER_CHANGED"
	CertAdded      = "CERT_ADDED"
	CertRenewed    = "CERT_RENEWED"
	CertDeleted    = "CERT_DELETED"
	RulesInUse     = "RULES_IN_USE"
	RulesOnTrial   = "RULES_ON_TRIAL"
	RulesDiscarded = "RULES_DISCARDED"
	CrowdSecOn     = "CROWDSEC_ON"
	CrowdSecOff    = "CROWDSEC_OFF"
)

// compareEvery is short, because a shared address can move twice within a round of the problems.
const compareEvery = 5 * time.Second

// Diary writes news. All fields but Launcher and Self are needed.
type Diary struct {
	Store    *store.Store
	Settings func() *store.Snapshot
	Hosts    *hosts.Service
	CrowdSec func() bool                      // it is on
	Self     func(context.Context) hosts.View // this host, if it carries traffic
	Launcher *launcher.Client                 // nil without one

	last   *picture
	active map[string]string // who has each shared address, by the address
}

// picture is what one look compares with the one before.
type picture struct {
	settings *store.Snapshot
	hosts    []hosts.View
	certs    []store.Certificate
	rules    store.RuleState
	crowdsec bool
	launcher *launcher.Status
}

// Run writes news until ctx ends.
func (d *Diary) Run(ctx context.Context) {
	d.active = map[string]string{}
	for {
		p, err := d.look(ctx)
		if err == nil {
			if d.last == nil {
				d.started(ctx, p)
			} else {
				d.compare(ctx, d.last, p)
			}
			d.last = p
		} else if ctx.Err() == nil {
			slog.Error("could not look for news", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(compareEvery):
		}
	}
}

func (d *Diary) look(ctx context.Context) (*picture, error) {
	p := &picture{settings: d.Settings(), crowdsec: d.CrowdSec()}
	var err1, err2, err3, err4 error
	p.hosts, err1 = d.Hosts.List(ctx)
	if d.Self != nil {
		p.hosts = append(p.hosts, d.Self(ctx))
	}
	p.certs, err2 = d.Store.Certificates(ctx)
	if st, err := d.Store.RuleState(ctx); err == nil {
		p.rules = *st
	} else if !errors.Is(err, store.ErrNotFound) {
		err3 = err
	}
	if d.Launcher != nil {
		p.launcher, err4 = d.Launcher.Status(ctx)
	}
	return p, errors.Join(err1, err2, err3, err4)
}

func (d *Diary) add(ctx context.Context, code, kind, object, name, message string) {
	d.Store.AddNews(ctx, store.Incident{Code: code, Kind: kind, Object: object, Name: name, Message: message})
}

func (d *Diary) compare(ctx context.Context, was, now *picture) {
	if a, b := was.launcher, now.launcher; a != nil && b != nil && a.OnTrial && !b.OnTrial {
		d.add(ctx, UpdateKept, "system", "", b.Running, "F12 "+b.Running+" passed its trial and stays.")
	}
	d.fleet(ctx, was.hosts, now.hosts)
	d.roles(ctx, now.hosts)
	if was.settings.Seq != now.settings.Seq {
		d.published(ctx, was.settings, now.settings)
	}
	d.certificates(ctx, was.certs, now.certs)
	d.rules(ctx, was.rules, now.rules)
	switch {
	case now.crowdsec && !was.crowdsec:
		d.add(ctx, CrowdSecOn, "crowdsec", "", "CrowdSec", "F12 now blocks the addresses that CrowdSec reports.")
	case !now.crowdsec && was.crowdsec:
		d.add(ctx, CrowdSecOff, "crowdsec", "", "CrowdSec", "CrowdSec was turned off. Its addresses are no longer blocked.")
	}
}

var filterWords = map[string]string{model.WAFBlock: "blocks attacks now", model.WAFLearn: "is learning now: attacks are reported, not blocked", model.WAFPatches: "uses only virtual patches now",
	"": "has no attack filter any more"}
