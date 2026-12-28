package live

// Saying in words what Envoy found, which needs the settings of the check.

import (
	"fmt"
	"slices"

	"github.com/roobir/f12/internal/model"
)

// Explain adds to each server that fails its check why it does.
func (s Sample) Explain(check func(pool string) (model.Monitor, bool)) {
	for id, members := range s.Pools {
		m, ok := check(id)
		if !ok {
			continue
		}
		for i := range members {
			if members[i].State == Failed && members[i].Fault != nil {
				members[i].Problem = members[i].Fault.Words(m)
			}
		}
	}
}

// Words says it as the end of a sentence about the server; empty if Envoy has not told the reason yet.
func (f Fault) Words(m model.Monitor) string {
	switch {
	case f.Kind == FaultConnection:
		return "no connection"
	case f.Kind == FaultTimeout:
		return fmt.Sprintf("no answer within %d s", m.Timeout)
	case f.Kind == FaultAnswer && m.Kind == "grpc":
		return "its gRPC service does not report that it is serving"
	case f.Kind != FaultAnswer || f.Status == 0:
		return ""
	}
	if m.Contains != "" && m.Accepts(f.Status) {
		return fmt.Sprintf("it answered %d, but without the expected text", f.Status)
	}
	return fmt.Sprintf("it answered %d instead of %s", f.Status, m.Expected())
}

// onlySome keeps the hosts that cannot reach a server if others can. seen is how many hosts know it.
func (m *Member) onlySome(seen int) {
	if len(m.FailedOn) == seen {
		m.FailedOn = nil
	}
	slices.Sort(m.FailedOn)
}
