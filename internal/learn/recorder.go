package learn

// What was seen, by site. It is kept in a file, not in the database: nothing depends on it, and it can be learned again.

import (
	"encoding/json"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
	"github.com/roobir/f12/internal/waf/attack"
)

const (
	maxPages  = 2000 // of one site
	maxFields = 200  // of one page
	saveEvery = 30 * time.Second

	// File is where it is kept, in the data directory.
	File = "learned.json"
)

// Page is one address with one method.
type Page struct {
	Path     string            `json:"path"`
	Method   string            `json:"method"`
	Requests int               `json:"requests"`
	Last     int64             `json:"last"` // Unix milliseconds
	Types    []string          `json:"types,omitempty"`
	Bytes    int64             `json:"bytes,omitempty"`
	Fields   map[string]*Field `json:"fields,omitempty"` // by where they are and name
	// Unnamed says that there were parameters or fields whose names F12 did not get, so what is known is not all.
	Unnamed Unnamed `json:"unnamed,omitzero"`
	Unsized bool    `json:"unsized,omitempty"` // content came without its size
}

// Recorder collects. The zero value is not ready; use Open.
type Recorder struct {
	path string

	mu      sync.Mutex
	sites   map[string]map[string]*Page
	changed bool
}

// Open reads what is there from before. A damaged file starts empty.
func Open(path string) *Recorder {
	r := &Recorder{path: path, sites: map[string]map[string]*Page{}}
	if raw, err := os.ReadFile(path); err == nil && (json.Unmarshal(raw, &r.sites) != nil || r.sites == nil) {
		r.sites = map[string]map[string]*Page{}
	}
	mend(r.sites)
	return r
}

// Sort takes the shapes out of events. Call keep once the other events are stored: when that fails, the same events come again, and
// would count twice.
func (r *Recorder) Sort(events []attack.Event) (others []attack.Event, keep func()) {
	out, shapes := make([]attack.Event, 0, len(events)), map[int]*Shape{}
	for i, e := range events {
		rest, s := Split(e)
		if rest != nil {
			out = append(out, waf.Named(*rest))
		}
		// What the filter would refuse teaches nothing.
		if s != nil && (rest == nil || onlyList(*rest)) {
			shapes[i] = s
		}
	}
	return out, func() {
		for i, e := range events {
			if s := shapes[i]; s != nil {
				r.add(e, s)
			}
		}
	}
}

// onlyList reports whether nothing but the list of endpoints minded. That is what suggestions are for.
func onlyList(e attack.Event) bool {
	return e.Score == 0 && !slices.ContainsFunc(e.Rules, func(x attack.Rule) bool { return decidesAlone(x) && !waf.IsEndpointRule(x.ID) })
}

func (r *Recorder) add(e attack.Event, s *Shape) {
	path := general(e.Path)
	if path == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	pages := r.sites[e.Site]
	if pages == nil {
		pages = map[string]*Page{}
		r.sites[e.Site] = pages
	}
	key := e.Method + " " + path
	p := pages[key]
	if p == nil {
		if len(pages) >= maxPages {
			return
		}
		p = &Page{Path: path, Method: e.Method, Fields: map[string]*Field{}}
		pages[key] = p
	}
	p.Requests++
	p.Last, p.Bytes = max(p.Last, e.At), max(p.Bytes, s.Bytes)
	if s.Type != "" && !slices.Contains(p.Types, s.Type) && len(p.Types) < 10 && model.ContentType(s.Type) {
		p.Types = append(p.Types, s.Type)
	}
	p.Unnamed.add(s.Unnamed)
	p.Unsized = p.Unsized || s.Type != "" && !s.Sized
	for _, v := range s.Values {
		p.field(v)
	}
	r.changed = true
}
