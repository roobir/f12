package syslog

// Turning what F12 knows into messages. Values come from fields that never hold a password, cookie or key.

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/roobir/f12/internal/access"
	"github.com/roobir/f12/internal/store"
)

// Kinds of messages.
const (
	kindEvent   = "event"
	kindAttack  = "attack"
	kindAudit   = "audit"
	kindRequest = "request"
	kindTest    = "test"
)

// event is about news, a problem that starts, or one that is over.
func event(i store.Incident, over bool) message {
	state, severity, at, text := "started", warning, i.Started, i.Message
	switch {
	case i.Severity == store.Info:
		state, severity = "news", info
	case over:
		state, severity, at, text = "over", notice, i.Ended, "Over: "+i.Message
	case i.Severity == "critical":
		severity = critical
	}
	return message{at: time.Unix(at, 0), severity: severity, kind: kindEvent, id: i.Code, text: text, fields: []field{
		{"code", i.Code}, {"state", state}, {"level", i.Severity}, {"group", store.GroupOf(i.Kind)}, {"object", i.Name}, {"event_id", strconv.FormatInt(i.ID, 10)}}}
}

func auditEntry(e store.AuditEntry) message {
	return message{at: time.Unix(e.At, 0), severity: notice, kind: kindAudit, id: "AUDIT", text: e.Actor + " " + e.Action + " " + e.Target,
		fields: []field{{"user", e.Actor}, {"ip", e.Client}, {"action", e.Action}, {"target", e.Target}}}
}

// attackFound describes a request that the filter stopped or would have stopped. matches adds what the rules found.
func attackFound(a store.Attack, site string, matches bool) message {
	id, result, severity := "ATTACK_REPORTED", "reported", notice
	if a.Blocked {
		id, result, severity = "ATTACK_BLOCKED", "blocked", warning
	}
	rules, first := make([]string, len(a.Rules)), ""
	for i, r := range a.Rules {
		rules[i] = strconv.Itoa(r.ID)
		if first == "" {
			first = r.Message
		}
	}
	m := message{at: time.UnixMilli(a.At), severity: severity, kind: kindAttack, id: id, text: fmt.Sprintf("%s %s on %s: %s", a.Client, result, site, first), fields: []field{
		{"result", result}, {"ip", a.Client}, {"site", site}, {"hostname", a.Host}, {"method", a.Method}, {"path", a.Path}, {"score", a.Score},
		{"rules", strings.Join(rules, ",")}, {"support_id", a.Request}, {"node", a.Node}}}
	if matches {
		var found []string
		for _, r := range a.Rules {
			found = append(found, strconv.Itoa(r.ID)+" "+r.Target+": "+r.Value)
		}
		m.fields = append(m.fields, field{"matches", strings.Join(found, "; ")})
	}
	return m
}

func request(r access.Request, site, node string) message {
	severity := info
	if r.Status >= 500 {
		severity = warning
	}
	crowdSec := ""
	if r.Listed != "" {
		if crowdSec = "watched"; r.Blocked {
			crowdSec = "blocked"
		}
	}
	return message{at: time.UnixMilli(r.At), severity: severity, kind: kindRequest, id: "REQUEST", text: fmt.Sprintf("%s %s %s%s %d", r.Client, r.Method, r.Host, r.Path, r.Status), fields: []field{
		{"ip", r.Client}, {"site", site}, {"hostname", r.Host}, {"method", r.Method}, {"path", r.Path}, {"status", r.Status}, {"bytes", r.Bytes},
		{"millis", r.Millis}, {"user_agent", r.Agent}, {"reason", r.Reason}, {"crowdsec", crowdSec}, {"support_id", r.Request}, {"node", node}}}
}
