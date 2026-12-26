package watch

// News about F12 itself: its starts and its updates.

import (
	"cmp"
	"context"

	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/update"
)

// started says which version runs now, and whether it is another one than before.
func (d *Diary) started(ctx context.Context, p *picture) {
	now, code, message := release.Current, Started, "F12 "+release.Current+" started."
	before, err := d.Store.LastNews(ctx, Started, Updated)
	if err == nil && before.Name != now {
		code, message = Updated, "F12 was updated from "+before.Name+" to "+now+"."
		if older(now, before.Name) {
			code, message = Updated, "F12 went back from "+before.Name+" to "+now+"."
		}
	}
	if p.launcher != nil && p.launcher.OnTrial {
		message += " It is on trial for ten minutes, and goes back by itself if it fails."
	}
	d.add(ctx, code, "system", "", now, message)
	d.undone(ctx, p.launcher)
	d.roles(ctx, p.hosts)
}

func older(a, b string) bool {
	x, err1 := release.ParseVersion(a)
	y, err2 := release.ParseVersion(b)
	return err1 == nil && err2 == nil && x.Compare(y) < 0
}

// undone tells about an update that failed its trial, once. The launcher remembers it until somebody
// dismisses the notice.
func (d *Diary) undone(ctx context.Context, l *launcher.Status) {
	if l == nil || l.Alert == nil {
		return
	}
	if last, err := d.Store.LastNews(ctx, UpdateUndone); err == nil && last.Started >= l.Alert.At.Unix() {
		return
	}
	d.add(ctx, UpdateUndone, "system", "", l.Alert.Version, "The update to F12 "+l.Alert.Version+" was undone, and "+l.Alert.Instead+" runs again: "+l.Alert.Reason+".")
}

// NewVersion tells once about each version that a look has found.
func (d *Diary) NewVersion(ctx context.Context, o *update.Offer) {
	version := cmp.Or(o.Install, o.Image)
	if version == "" {
		return
	}
	if last, err := d.Store.LastNews(ctx, NewVersion); err == nil && last.Name == version {
		return
	}
	message := "F12 " + version + " is available."
	if o.Security {
		message = "F12 " + version + " is available, and closes a security problem."
	}
	d.Store.AddNews(ctx, store.Incident{Code: NewVersion, Kind: "system", Name: version, Message: message})
}
