package watch

// The comparisons behind the news, one for each kind of object.

import (
	"context"
	"fmt"
	"strings"

	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func titleOf(h *hosts.View) string {
	if h.Local {
		return "This host"
	}
	return h.Name
}

// fleet notices what people and updates do with hosts. That one is lost is a problem, not news.
func (d *Diary) fleet(ctx context.Context, was, now []hosts.View) {
	before := map[string]hosts.View{}
	for _, h := range was {
		before[h.ID] = h
	}
	for i := range now {
		h := &now[i]
		old, known := before[h.ID]
		if !known {
			continue // joining has an entry of its own
		}
		name := titleOf(h)
		if h.Standby != old.Standby {
			if h.Standby {
				d.add(ctx, HostOut, "hosts", h.ID, h.Name, name+" was taken out of service.")
			} else {
				d.add(ctx, HostBack, "hosts", h.ID, h.Name, name+" is back in service.")
			}
		}
		switch {
		case h.Local: // it says so itself when it starts
		case h.Version != old.Version && old.Version != "":
			d.add(ctx, HostUpdated, "hosts", h.ID, h.Name, fmt.Sprintf("%s runs F12 %s now, instead of %s.", name, h.Version, old.Version))
		case h.Started != old.Started && old.Started > 0 && h.Started > 0:
			d.add(ctx, HostRestarted, "hosts", h.ID, h.Name, name+" restarted.")
		}
	}
}

// roles notices when a shared address moves. For a moment, both hosts or none can have it.
func (d *Diary) roles(ctx context.Context, all []hosts.View) {
	holders := map[string][]*hosts.View{}
	for i := range all {
		if h := &all[i]; h.Shared != nil && h.Shared.Here && h.Online {
			holders[h.Shared.Address] = append(holders[h.Shared.Address], h)
		}
	}
	for address, list := range holders {
		if len(list) != 1 {
			continue
		}
		h, old := list[0], d.active[address]
		if old == "" { // after a start, the log knows who had it
			if last, err := d.Store.LastNews(ctx, HostActive, HostHolds); err == nil && strings.Contains(last.Message, address) {
				old = last.Object
			}
		}
		d.active[address] = h.ID
		if old != h.ID {
			code, message := HostActive, titleOf(h)+" took over the shared address "+address+", so visitors come to it now."
			if old == "" {
				code, message = HostHolds, titleOf(h)+" has the shared address "+address+"."
			}
			d.add(ctx, code, "hosts", h.ID, h.Name, message)
		}
	}
}

func (d *Diary) published(ctx context.Context, was, now *store.Snapshot) {
	message := fmt.Sprintf("Version %d of the settings was published by %s", now.Seq, now.Author)
	if now.Comment != "" {
		message += ": " + now.Comment
	}
	d.add(ctx, Published, "settings", fmt.Sprint(now.Seq), fmt.Sprintf("Version %d", now.Seq), message+".")
	modes := map[string]string{}
	for _, s := range was.Config.Sites {
		modes[s.ID] = s.WAF.Mode
	}
	for _, s := range now.Config.Sites {
		if old, known := modes[s.ID]; known && old != s.WAF.Mode && s.Kind == model.KindHTTP {
			d.add(ctx, SiteFilter, "sites", s.ID, s.Name, s.Name+" "+filterWords[s.WAF.Mode]+".")
		}
	}
}

var origins = map[string]string{store.SourceACME: "was issued", store.SourceImport: "was imported", store.SourceRequest: "was signed by your authority",
	store.SourceOwn: "was signed by F12's own authority", store.SourceSelf: "was made and signed by itself"}

func (d *Diary) certificates(ctx context.Context, was, now []store.Certificate) {
	before := map[string]store.Certificate{}
	for _, c := range was {
		before[c.ID] = c
	}
	for _, c := range now {
		old := before[c.ID]
		delete(before, c.ID)
		if c.NotAfter == 0 || c.NotAfter == old.NotAfter {
			continue // still waits for its first issue, or is the same
		}
		name := strings.Join(c.Names, ", ")
		if old.NotAfter == 0 {
			d.add(ctx, CertAdded, "certificates", c.ID, name, "A certificate for "+name+" "+origins[c.Source]+".")
		} else {
			d.add(ctx, CertRenewed, "certificates", c.ID, name, "The certificate for "+name+" was renewed.")
		}
	}
	for _, c := range before {
		name := strings.Join(c.Names, ", ")
		d.add(ctx, CertDeleted, "certificates", c.ID, name, "The certificate for "+name+" was deleted.")
	}
}

func (d *Diary) rules(ctx context.Context, was, now store.RuleState) {
	if was.Active != "" && was.Active != now.Active {
		d.add(ctx, RulesInUse, "rules", now.Active, "Filter rules "+now.Active, "The attack filter uses rules "+now.Active+" now, instead of "+was.Active+".")
	}
	if was.Staged == now.Staged {
		return
	}
	if now.Staged != "" {
		d.add(ctx, RulesOnTrial, "rules", now.Staged, "Filter rules "+now.Staged, "Filter rules "+now.Staged+" are on trial: they report, and block nothing yet.")
	} else if was.Staged != now.Active {
		d.add(ctx, RulesDiscarded, "rules", was.Staged, "Filter rules "+was.Staged, "The trial of filter rules "+was.Staged+" ended without using them.")
	}
}
