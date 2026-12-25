package report

import "github.com/roobir/f12/internal/model"

// Group is one rule that found something in one place.
type Group struct {
	model.Exclusion        // what allowing it means
	Message         string `json:"message"`
	Severity        string `json:"severity"`
	Requests        int    `json:"requests"`
	Visitors        int    `json:"visitors"`
	// Local says that some of them came from private addresses, so probably from people one knows.
	Local  bool   `json:"local"`
	First  int64  `json:"first"` // Unix milliseconds
	Last   int64  `json:"last"`
	Value  string `json:"value,omitempty"` // the newest example
	Method string `json:"method"`
	// Fixed says that F12 cannot make an exception for it.
	Fixed bool `json:"fixed,omitempty"`

	visitors map[string]bool
}

// Kind is a number of requests that the same groups matched. One that is still blocked blocks them all.
type Kind struct {
	Groups   []int `json:"groups"`
	Requests int   `json:"requests"`
}

// Report is the result for one site.
type Report struct {
	Requests int     `json:"requests"`
	Visitors int     `json:"visitors"`
	First    int64   `json:"first"`
	Last     int64   `json:"last"`
	Lost     int64   `json:"lost"` // events that were too many to keep
	Groups   []Group `json:"groups"`
	Kinds    []Kind  `json:"kinds"`
	// Hidden counts groups that did not fit. Nothing can be allowed for them here.
	Hidden int `json:"hidden"`
}
