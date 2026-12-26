package attack

// Turns what Coraza writes about a request into an event.

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/corazawaf/coraza/v3/experimental/plugins/plugintypes"
)

var scoreRE = regexp.MustCompile(`Total Score: (\d+)`)

// Rules in these ranges only add up scores, or belong to F12.
func isBookkeeping(id int) bool { return id >= 949000 && id < 950000 || id >= 980000 || id < 200000 }

// refuses finds the rules that end a request, such as the one that compares the score with the
// threshold. Others only add to the score. They say "block", which base in the package waf turns into "pass".
var refuses = regexp.MustCompile(`(?i)[\s,"'](?:deny|drop|redirect:[^,"']+)\s*(?:[,"'\\]|$)`)

// describe also returns whether the request was blocked, or would have been outside of learning. Since
// 3.9.0, Coraza writes about every request that a rule matched, also those that stay below the threshold.
func describe(log plugintypes.AuditLog) (event *Event, decided bool) {
	t := log.Transaction()
	path, _, _ := strings.Cut(t.Request().URI(), "?")
	e := &Event{At: t.UnixTimestamp() / int64(time.Millisecond), Request: t.ID(), Client: t.ClientIP(), Host: t.ServerID(),
		Method: t.Request().Method(), Path: path, Blocked: t.IsInterrupted(), Rules: []Rule{}}
	for _, m := range log.Messages() {
		d := m.Data()
		if s := scoreRE.FindStringSubmatch(d.Msg()); s != nil && d.ID() >= 949000 {
			e.Score, _ = strconv.Atoi(s[1])
		}
		decided = decided || refuses.MatchString(d.Raw())
		if isBookkeeping(d.ID()) || len(e.Rules) == maxRules {
			continue
		}
		r := Rule{ID: d.ID(), Message: d.Msg(), Severity: d.Severity().String()}
		r.Target, r.Value = matched(d.Data())
		e.Rules = append(e.Rules, r)
	}
	limited := e.Limited()
	return &limited, decided || e.Blocked
}
