package agent

// Firewall rules of this host. Envoy reads them from disk, so they have to be there, and complete,
// before Envoy gets settings that name them.

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/schemas"
)

// source fetches a pack from the control host.
type source func(ctx context.Context, version string) ([]byte, error)

// place puts the schemas of endpoints on the disk. They come with the settings.
func (p *proxy) place(files map[string][]byte) error {
	return schemas.Install(schemas.Dir(p.rules), files)
}

// bring fetches the packs that are missing or damaged. When the control host cannot be reached,
// lost is true, and trying again helps.
func bring(ctx context.Context, root string, refs []rulepack.Ref, get source) (lost bool, err error) {
	for _, ref := range refs {
		if _, err := rulepack.Find(root, ref); err == nil {
			continue
		}
		archive, err := get(ctx, ref.Version)
		if err != nil {
			return true, fmt.Errorf("fetch firewall rules %s: %w", ref.Version, err)
		}
		pack, err := rulepack.Read(archive)
		if err != nil {
			return false, fmt.Errorf("firewall rules %s: %w", ref.Version, err)
		}
		if pack.Ref() != ref { // the settings come over the same authenticated connection and decide
			return false, fmt.Errorf("firewall rules %s are not the ones that the settings name", ref.Version)
		}
		if _, err := pack.Install(root); err != nil {
			return false, fmt.Errorf("store firewall rules %s: %w", ref.Version, err)
		}
		slog.Info("got new firewall rules", "version", ref.Version)
	}
	return false, nil
}

// tidy removes packs that neither the running settings nor the way back need.
func (p *proxy) tidy() {
	keep, files := []string{}, []map[string][]byte{}
	for _, s := range []*settings{p.good, p.before} {
		if s != nil {
			files = append(files, s.out.Schemas)
			for _, ref := range s.out.Rules {
				keep = append(keep, ref.Version)
			}
		}
	}
	if err := rulepack.Prune(p.rules, keep...); err != nil {
		slog.Warn("old firewall rules cannot be removed", "err", err)
	}
	if err := schemas.Prune(schemas.Dir(p.rules), files...); err != nil {
		slog.Warn("old schemas cannot be removed", "err", err)
	}
}
