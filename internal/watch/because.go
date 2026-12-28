package watch

// Why a server fails its health check, in the words of a message.

import (
	"strings"

	"github.com/roobir/f12/internal/live"
)

// because adds why a server fails, as far as it is known.
func because(m live.Member) string {
	out := ""
	if m.Problem != "" {
		out = ": " + m.Problem
	}
	if len(m.FailedOn) == 0 {
		return out
	}
	names := []string{}
	for _, host := range m.FailedOn {
		if host == "" {
			host = "the control host"
		}
		names = append(names, host)
	}
	return " from " + strings.Join(names, ", ") + out
}

func firstReason(members []live.Member) string {
	for _, m := range members {
		if m.State == live.Failed {
			return because(m)
		}
	}
	return ""
}
