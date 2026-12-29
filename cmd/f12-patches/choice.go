package main

// What the files of the hub hold, and what a person decided about them.

import "github.com/roobir/f12/internal/patch"

// choice is what a person decided about one file of the hub.
type choice struct {
	Group   string `json:"group"`
	ID      string `json:"id,omitempty"`      // instead of the one in the name of the file
	Product string `json:"product,omitempty"` // instead of the label
	Effect  string `json:"effect,omitempty"`
	Caution string `json:"caution,omitempty"`
	// Body is where to look instead of the raw body, which F12 does not keep for forms with files, JSON and XML.
	Body []string `json:"body,omitempty"`
	// Rules replace those of the hub where they cannot work in F12, or stop harmless requests.
	Rules []patch.Rule `json:"rules,omitempty"`
	About string       `json:"about,omitempty"`
}

type hubFile struct {
	Description string `yaml:"description"`
	Rules       []node `yaml:"rules"`
	Labels      struct {
		Label string `yaml:"label"`
	} `yaml:"labels"`
}
