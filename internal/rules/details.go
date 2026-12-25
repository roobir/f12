package rules

import "context"

// details never change for a version, so they are read once.
type details struct {
	ids       map[int]bool
	changelog string
	urgent    bool
}

func (s *Service) details(ctx context.Context, version string) (*details, error) {
	s.mu.Lock()
	d := s.known[version]
	s.mu.Unlock()
	if d != nil {
		return d, nil
	}
	p, err := s.pack(ctx, version)
	if err != nil {
		return nil, err
	}
	d = &details{p.IDs(), p.Manifest.Changelog, p.Manifest.Urgent}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.known[version] = d
	return d, nil
}

// gone lists the exceptions that work now and would do nothing with the other pack. The firewall
// itself does not say so.
func (s *Service) gone(ctx context.Context, active, version string) ([]Gone, error) {
	now, err := s.details(ctx, active)
	if err != nil {
		return nil, err
	}
	then, err := s.details(ctx, version)
	if err != nil {
		return nil, err
	}
	out := []Gone{}
	snap, _ := s.Control.Active()
	for _, site := range snap.Config.Sites {
		for _, e := range site.WAF.Exclusions {
			if now.ids[e.RuleID] && !then.ids[e.RuleID] {
				out = append(out, Gone{site.Name, e.RuleID})
			}
		}
	}
	return out, nil
}
