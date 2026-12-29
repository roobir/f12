package learn

// Reading, forgetting and saving what was recorded.

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"slices"
	"time"
)

// mend gives pages without fields their map back, which the file leaves out, and drops what is no page.
func mend(sites map[string]map[string]*Page) {
	for _, pages := range sites {
		for key, p := range pages {
			if p == nil || p.Path == "" {
				delete(pages, key)
				continue
			}
			if p.Fields == nil {
				p.Fields = map[string]*Field{}
			}
			for name, f := range p.Fields {
				if f == nil {
					delete(p.Fields, name)
				}
			}
		}
	}
}

// Forget removes what was seen on a site.
func (r *Recorder) Forget(site string) error {
	r.mu.Lock()
	delete(r.sites, site)
	r.changed = true
	r.mu.Unlock()
	return r.Save()
}

// Pages returns what was seen on a site.
func (r *Recorder) Pages(site string) []Page {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Page, 0, len(r.sites[site]))
	for _, p := range r.sites[site] {
		x := *p
		x.Types, x.Fields = slices.Clone(p.Types), map[string]*Field{}
		for k, f := range p.Fields {
			y := *f
			x.Fields[k] = &y
		}
		out = append(out, x)
	}
	return out
}

// Run saves from time to time, and at the end.
func (r *Recorder) Run(ctx context.Context) {
	tick := time.NewTicker(saveEvery)
	defer tick.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
		if err := r.Save(); err != nil {
			slog.Warn("what F12 learned about endpoints was not saved", "err", err)
		}
	}
}

// Save writes the file if something changed.
func (r *Recorder) Save() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.changed {
		return nil
	}
	raw, err := json.Marshal(r.sites)
	if err != nil {
		return err
	}
	if err := os.WriteFile(r.path+".new", raw, 0o600); err != nil {
		return err
	}
	r.changed = false
	return os.Rename(r.path+".new", r.path)
}
