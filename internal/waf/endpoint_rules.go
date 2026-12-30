package waf

// What one endpoint takes: its parameters and its body.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/schemas"
)

// builder writes the rules of one endpoint.
type builder struct {
	id           int
	path         string
	action, last string
	rules        []string
}

// quiet adds a rule that only changes how the rest works.
func (b *builder) quiet(phase int, condition, actions string) {
	b.rules = append(b.rules, fmt.Sprintf(`%s "id:%d,phase:%d,pass,nolog,noauditlog,t:none,%s"`, condition, b.id, phase, actions))
	b.id++
}

// byLength is for the end of a condition that compares the length of a value. An expression of a person can have any other sign.
const byLength = "\x00t:length"

// refuse adds a rule that ends the request when all conditions hold.
func (b *builder) refuse(phase int, text string, conditions ...string) {
	for i, c := range conditions {
		c, transform, _ := strings.Cut(c, "\x00")
		actions := "t:none"
		if transform != "" {
			actions += "," + transform
		}
		if i == 0 {
			actions = fmt.Sprintf("id:%d,phase:%d,%s,msg:'%s (%s)',%s,%s", b.id, phase, b.action, text, b.path, found, actions)
		}
		if i < len(conditions)-1 {
			actions += ",chain"
		} else {
			actions += b.last
		}
		b.rules = append(b.rules, fmt.Sprintf(`SecRule %s "%s"`, c, actions))
	}
	b.id++
}

func endpointRules(i int, e model.Endpoint, block bool, l *model.EndpointList, dir string) []string {
	b := &builder{id: ruleOf(i) + 2, path: strings.ReplaceAll(e.Path, "'", "")}
	b.action, b.last = refusal(block)
	end := fmt.Sprintf("F12_EP_%d", i)
	b.quiet(1, fmt.Sprintf(`SecRule TX:f12_ep "!@eq %d"`, i), "skipAfter:"+end)
	b.quiet(2, fmt.Sprintf(`SecRule TX:f12_ep "!@eq %d"`, i), "skipAfter:"+end)
	actions := []string{}
	if e.Level > 0 {
		actions = append(actions, fmt.Sprintf("setvar:tx.blocking_paranoia_level=%d", e.Level))
	}
	for _, r := range e.RulesOff {
		actions = append(actions, exceptionFor(r))
	}
	if len(actions) > 0 {
		b.quiet(1, "SecAction", strings.Join(actions, ","))
	}
	if !strings.HasSuffix(e.Path, "*") { // the parts of the address would be others for the app
		b.refuse(1, "The address has an encoded slash", `REQUEST_URI_RAW "@rx (?i)^[^?]*%(?:2f|5c)"`)
	}
	b.body(e.Body, l, dir)
	b.parameters(e, l.Tracking)
	return append(b.rules, `SecMarker "`+end+`"`)
}

func (b *builder) parameters(e model.Endpoint, tracking bool) {
	names := []string{}
	if tracking {
		names = append(names, model.TrackingParameters)
	}
	for _, p := range e.Parameters {
		switch p.In {
		case model.InQuery:
			names = append(names, regexp.QuoteMeta(p.Name))
			b.value(1, "ARGS_GET:"+p.Name, p)
		case model.InHeader:
			b.value(1, "REQUEST_HEADERS:"+p.Name, p)
		case model.InCookie:
			b.value(1, "REQUEST_COOKIES:"+p.Name, p)
		}
	}
	if !e.AnyParameter {
		b.names(1, "ARGS_GET_NAMES", names, "This address has no such parameter")
	}
}

func (b *builder) names(phase int, collection string, known []string, text string) {
	b.refuse(phase, text, fmt.Sprintf(`%s "!@rx ^(?:%s)$"`, collection, strings.Join(append(known, `\b\B`), "|")))
}

func (b *builder) body(x *model.Body, l *model.EndpointList, dir string) {
	const sent, length = `REQUEST_BODY_LENGTH "@gt 0"`, "REQUEST_HEADERS:Content-Length"
	if x == nil {
		b.refuse(1, "Nothing can be sent to this address", length+` "!@rx ^0*$"`)
		b.quiet(1, "SecAction", "ctl:requestBodyAccess=On") // otherwise a file would not even be counted
		b.refuse(2, "Nothing can be sent to this address", sent)
		return
	}
	kind := typeExpression(x.Types)
	b.refuse(1, "This address does not take content of this type", fmt.Sprintf(`REQUEST_HEADERS:Content-Type "!@rx %s"`, kind))
	b.quiet(1, fmt.Sprintf(`SecRule REQUEST_HEADERS:Content-Type "@rx %s"`, kind), "ctl:ruleRemoveById=920420") // the same check, for all addresses
	b.refuse(2, "The content does not say what type it has", sent, `&REQUEST_HEADERS:Content-Type "@eq 0"`)
	if x.Required {
		b.refuse(1, "Something has to be sent to this address", length+` "@rx ^0+$"`)
		b.refuse(1, "Something has to be sent to this address", `&REQUEST_HEADERS:Content-Type "@eq 0"`)
	}
	if x.MaxKB > 0 {
		b.quiet(1, "SecRule &"+length+` "@eq 0"`, "ctl:requestBodyAccess=On") // a picture would not be counted either
		b.refuse(1, "The content is too large for this address", fmt.Sprintf(`%s "@gt %d"`, length, x.MaxKB<<10))
		b.refuse(2, "The content is too large for this address", fmt.Sprintf(`REQUEST_BODY_LENGTH "@gt %d"`, x.MaxKB<<10))
		b.refuse(2, "The content does not say how large it is", `INBOUND_DATA_ERROR "@eq 1"`, "&"+length+` "@eq 0"`)
	}
	if x.Schema != "" || len(x.Fields) > 0 || !x.AnyField && isForm(x.Types) {
		b.refuse(2, "The content is larger than the filter reads, so it cannot be compared", `INBOUND_DATA_ERROR "@eq 1"`)
	}
	if x.Schema != "" {
		b.refuse(2, "The content could not be read", `REQBODY_ERROR "!@eq 0"`)
		b.refuse(2, "The content does not fit the schema "+x.Schema, `REQUEST_HEADERS:Content-Type "@rx (?i)^[^;]*json"`,
			`REQUEST_BODY "@validateSchema `+filepath.ToSlash(filepath.Join(dir, schemas.Name(l.Schemas[x.Schema])))+`"`)
	}
	if isForm(x.Types) {
		b.form(x)
	}
	for _, f := range x.Base64 {
		b.quiet(2, "SecRule ARGS_POST:"+selector(f)+` "@rx ^.+$"`, decode)
	}
}
