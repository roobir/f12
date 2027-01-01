package machine

import (
	"strings"
	"testing"
)

func TestCleanKeepsWhatF12Says(t *testing.T) {
	h := Health{Processes: []Process{{Name: Proxy, Memory: 1}, {Name: Control}, {Name: Launcher}}, Parts: []Part{{Name: "database", Size: 1}}}
	h.Clean()
	if len(h.Processes) != 3 || h.Processes[0].Memory != 1 || len(h.Parts) != 1 || h.Parts[0].Name != "database" {
		t.Errorf("%+v", h)
	}
}

func TestCleanDropsInventions(t *testing.T) {
	h := Health{}
	for range 50_000 {
		h.Processes = append(h.Processes, Process{Name: "invented"}, Process{Name: Proxy})
		h.Parts = append(h.Parts, Part{Name: strings.Repeat("é", 500)})
	}
	h.Clean()
	if len(h.Processes) != maxProcesses || h.Processes[0].Name != Proxy || len(h.Parts) != maxParts || len(h.Parts[0].Name) > maxName {
		t.Errorf("%d processes, %d parts", len(h.Processes), len(h.Parts))
	}
}
