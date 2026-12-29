package model

// How strict the attack filter is.

import "slices"

// WAFProfile tunes the attack filter for the sites that use it.
type WAFProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Paranoia 1 suits most sites; 4 finds the most and also raises the most false alarms.
	Paranoia int `json:"paranoia"`
	// Threshold is the score that blocks a request. A critical rule counts 5.
	Threshold int `json:"threshold"`
	// BodyKB is how much of a request body is inspected.
	BodyKB int `json:"bodyKb"`
	// RejectLarger blocks larger bodies instead of letting the rest through uninspected.
	RejectLarger bool `json:"rejectLarger"`
	// Decode says what happens to attacks in values that look like base64: empty reports them, or DecodeBlock, DecodeOff.
	Decode string `json:"decode,omitempty"`
}

// Values of WAFProfile.Decode.
const (
	DecodeWatch = ""
	DecodeBlock = "block"
	DecodeOff   = "off"
)

// DefaultWAFProfile is for sites that do not choose one.
var DefaultWAFProfile = WAFProfile{Paranoia: 1, Threshold: 5, BodyKB: 128}

// WAFProfile returns the profile with an ID, or the default one.
func (c *Config) WAFProfile(id string) WAFProfile {
	for _, p := range c.WAF {
		if p.ID == id {
			return p
		}
	}
	return DefaultWAFProfile
}

// MaxBodyKB stays below the 1 MB that Envoy can hold back while a body is inspected.
const MaxBodyKB = 512

func (p WAFProfile) validate(k checker) {
	k.check(p.Paranoia >= 1 && p.Paranoia <= 4, "paranoia", "the paranoia level must be 1-4")
	k.check(slices.Contains([]string{DecodeWatch, DecodeBlock, DecodeOff}, p.Decode), "decode", "unknown choice %q for values in base64", p.Decode)
	k.check(p.Threshold >= 1 && p.Threshold <= 1000, "threshold", "the blocking score must be 1-1000")
	k.check(p.BodyKB >= 1 && p.BodyKB <= MaxBodyKB, "bodyKb", "inspect between 1 and %d KB of a body", MaxBodyKB)
}
