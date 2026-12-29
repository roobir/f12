package model

import "testing"

// Somebody who switches the filter off in a hurry must not be stopped by a list that needs it.
func TestEndpointsWithoutFilter(t *testing.T) {
	for mode, problems := range map[string]int{WAFOff: 0, WAFLearn: 1} {
		var out Problems
		SiteWAF{Mode: mode, EndpointsID: "gone", Endpoints: PatchBlock, RecordFrom: []string{"10.0.0.0/8"}}.validateEndpoints(checker{"sites", "s", "s", &out}, nil)
		if len(out) != problems {
			t.Errorf("mode %q: %v", mode, out)
		}
	}
}
