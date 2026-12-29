package hosts

import (
	"context"

	"github.com/roobir/f12/internal/release"
)

// Older lists the hosts that are there and run something before a version.
func (s *Service) Older(ctx context.Context, than string) ([]string, error) {
	limit, err := release.ParseVersion(than)
	if err != nil {
		return nil, err
	}
	list, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, h := range list {
		if v, err := release.ParseVersion(h.Version); err == nil && h.Online && v.Compare(limit) < 0 {
			out = append(out, h.Name)
		}
	}
	return out, nil
}
