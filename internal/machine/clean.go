package machine

// Limits for what another host says about itself.

import "strings"

const (
	maxProcesses = 10 // F12 has three
	maxParts     = 20
	maxName      = 64
)

// Clean drops what F12 itself would never say. Each process and part is kept for months, so a host that was taken over
// could fill the disk of the control host with them.
func (h *Health) Clean() {
	kept := []Process{}
	for _, p := range h.Processes {
		if len(kept) < maxProcesses && (p.Name == Proxy || p.Name == Control || p.Name == Launcher) {
			kept = append(kept, p)
		}
	}
	h.Processes = kept
	h.Parts = append([]Part(nil), h.Parts[:min(len(h.Parts), maxParts)]...)
	for i := range h.Parts {
		h.Parts[i].Name = strings.ToValidUTF8(h.Parts[i].Name[:min(len(h.Parts[i].Name), maxName)], "")
	}
}
