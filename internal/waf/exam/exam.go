// Package exam sends attacks and ordinary requests through the filter of a site, inside this process.
// The app never gets them, and nothing is reported as an attack.
package exam

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf"
)

const (
	// Within limits a whole exam. A control host also carries traffic, so it runs on one processor.
	Within = 30 * time.Second
	levels = 4
)

// ErrBusy means that another exam is running.
var ErrBusy = errors.New("another test is running; try again in a moment")

var running sync.Mutex

// Answer is what the filter does with one request.
type Answer struct {
	Case
	Stopped bool `json:"stopped"`
	// Without says whether it is stopped without the exceptions of the site.
	Without bool `json:"without"`
	// Levels says the same for each filter level, from 1 to 4.
	Levels []bool `json:"levels,omitempty"`
	Rules  []int  `json:"rules"` // that matched, without those that only count
}

// Result is a complete exam.
type Result struct {
	Rules     string   `json:"rules"` // version of the rules
	Level     int      `json:"level"`
	Threshold int      `json:"threshold"`
	BodyKB    int      `json:"bodyKb"`
	Mode      string   `json:"mode"` // what the site does with attacks now
	Answers   []Answer `json:"answers"`
	Millis    int64    `json:"millis"`
}

// Options say what to leave out.
type Options struct {
	// Brief leaves out the comparison with other levels.
	Brief bool
}

// Run examines the filter of a site as if it was blocking.
func Run(ctx context.Context, s model.Site, p model.WAFProfile, f waf.Filter, o Options) (*Result, error) {
	if !running.TryLock() {
		return nil, ErrBusy
	}
	defer running.Unlock()
	ctx, cancel := context.WithTimeout(ctx, Within)
	defer cancel()
	start := time.Now()
	out := &Result{Rules: f.Rules.Version, Level: p.Paranoia, Threshold: p.Threshold, BodyKB: p.BodyKB, Mode: s.WAF.Mode}
	f.Socket, f.Trial, s.WAF.Mode = "", false, model.WAFBlock // only Envoy reports
	s.WAF.EndpointsID = ""                                    // the requests here are for no app in particular, so a list would refuse them all
	cases, host := CasesFor(kindOf(s.WAF.App, f.Config)), hostOf(s)
	with, err := ask(ctx, s, p, f, host, cases)
	if err != nil {
		return nil, err
	}
	without := with
	if len(s.WAF.Exclusions) > 0 {
		open := s
		open.WAF.Exclusions = nil
		if without, err = ask(ctx, open, p, f, host, cases); err != nil {
			return nil, err
		}
	}
	for i, c := range cases {
		out.Answers = append(out.Answers, Answer{Case: c, Stopped: with[i].stopped, Without: without[i].stopped, Rules: with[i].rules})
	}
	for level := 1; level <= levels && !o.Brief; level++ {
		other, at := p, with
		if other.Paranoia = level; level != p.Paranoia {
			if at, err = ask(ctx, s, other, f, host, cases); err != nil {
				return nil, err
			}
		}
		for i := range out.Answers {
			out.Answers[i].Levels = append(out.Answers[i].Levels, at[i].stopped)
		}
	}
	out.Millis = time.Since(start).Milliseconds()
	return out, nil
}

// kindOf returns the built-in app that this one is, or started as a copy of: its requests should still work.
func kindOf(app string, c *model.Config) string {
	if c != nil {
		if own := c.App(app); own != nil && own.Base != "" {
			return own.Base
		}
	}
	return app
}

// hostOf returns a name that the site answers to.
func hostOf(s model.Site) string {
	if len(s.Hostnames) == 0 {
		return "example.com"
	}
	return strings.Replace(s.Hostnames[0], "*", "www", 1)
}

type verdict struct {
	stopped bool
	rules   []int
	all     []int // also those that nobody can switch off
}

// ask loads one filter and sends every request through it.
func ask(ctx context.Context, s model.Site, p model.WAFProfile, f waf.Filter, host string, cases []Case) (out []verdict, err error) {
	w, err := waf.Load(s, p, f)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, waf.Unload(w)) }()
	out = make([]verdict, len(cases))
	for i, c := range cases {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		tx := w.NewTransaction()
		out[i].stopped = c.send(tx, host)
		for _, m := range tx.MatchedRules() {
			out[i].all = append(out[i].all, m.Rule().ID())
			if id := m.Rule().ID(); model.Excludable(id) && m.Rule().Severity() > 0 && !slices.Contains(out[i].rules, id) {
				out[i].rules = append(out[i].rules, id)
			}
		}
		if err := tx.Close(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
