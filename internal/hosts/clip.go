package hosts

// Limits for what other hosts say.

import (
	"maps"
	"strings"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/live"
)

const maxPools = 5000 // in one report

// clip never leaves half a character behind, which PostgreSQL would refuse to store.
func clip(text string, limit int) string {
	return strings.ToValidUTF8(text[:min(len(text), limit)], "")
}

// clean limits a report, which stays in memory until the next one. exists tells which sites there are.
func clean(in *link.Report, exists func(string) bool) {
	in.Version, in.Engine, in.Problem = clip(in.Version, 64), clip(in.Engine, 64), clip(in.Problem, maxText)
	if u := in.Updates; u != nil {
		u.Platform, u.Tried, u.Problem, u.Undone = clip(u.Platform, 64), clip(u.Tried, 64), clip(u.Problem, maxText), clip(u.Undone, maxText)
	}
	if in.Base != nil {
		in.Base.Clean()
	}
	if in.Sample != nil {
		maps.DeleteFunc(in.Sample.Sites, func(id string, _ live.Site) bool { return !exists(id) })
		if len(in.Sample.Pools) > maxPools {
			in.Sample.Pools = nil
		}
	}
	if in.Machine != nil {
		in.Machine.Clean()
	}
	if in.Shared != nil {
		in.Shared.Address = clip(in.Shared.Address, 64)
	}
}
