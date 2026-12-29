package waf

// Values in base64. The rules see only letters and numbers there, so the filter puts the plain text beside the value, and lets
// the rules that search parameters look at it too.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/rulepack"
	"github.com/roobir/f12/internal/waf/attack"
)

// How the names of decoded values start; the name of the value follows. The filter only reports what it finds in a guess.
const (
	plain   = "f12_plain_"
	guessed = "f12_guess_"
	// again is before the name of a value that the second condition of a rule looked at.
	again = "MATCHED_VARS:"
)

// decode stands for the last actions of a rule that found a value which has to be base64.
const decode = "t:base64DecodeExt,capture,setvar:'tx." + plain + "%{MATCHED_VAR_NAME}=%{TX.0}'"

// A plus sign that is not written as %2B arrives as a space, and long values can have line ends. Apps skip both, and so does the
// engine. Ordinary text passes this too, but is not readable once decoded.
const (
	encoded  = `@rx ^[A-Za-z0-9+/_\s-]{8,}={0,2}\s*$`
	readable = `@rx ^[\t\n\r\x20-\x7e]{6,}$`
)

// guess finds values that look like base64 and are readable text inside. Pictures and keys are not.
func guess(p model.WAFProfile, copies string) string {
	name, more := plain, ""
	switch p.Decode {
	case model.DecodeOff:
		return ""
	case model.DecodeWatch:
		name = guessed
		more = "\n" + `SecRule &TX:f12_guess "@eq 0" "id:200021,phase:2,pass,nolog,noauditlog,t:none,skipAfter:F12_GUESS"` + "\n" +
			strings.ReplaceAll(copies, rulepack.Variables, "TX:/^"+guessed+"/") + "\nSecMarker F12_GUESS"
	}
	return `SecRule ARGS|REQUEST_COOKIES|REQUEST_BASENAME "` + encoded + `" "id:200020,phase:2,pass,nolog,noauditlog,t:none,chain"
  SecRule MATCHED_VARS "` + readable + `" "t:none,t:base64DecodeExt,capture,setvar:tx.f12_guess=1,setvar:'tx.` + name + `%{MATCHED_VAR_NAME}=%{TX.0}'"` + more
}

// decodes reports whether any value of a site may be decoded for the rules that block.
func decodes(p model.WAFProfile, l *model.EndpointList) bool {
	return p.Decode == model.DecodeBlock || l != nil && slices.ContainsFunc(l.Endpoints, func(e model.Endpoint) bool {
		list := e.Parameters
		if e.Body != nil {
			list = slices.Concat(list, e.Body.Fields)
		}
		return e.Body != nil && len(e.Body.Base64) > 0 || slices.ContainsFunc(list, func(q model.Parameter) bool { return q.Type == model.TypeBase64 })
	})
}

// alsoPlain gives decoded values to the rules that search parameters.
func alsoPlain(rules []int) string {
	out := make([]string, len(rules))
	for i, id := range rules {
		out[i] = fmt.Sprintf(`SecRuleUpdateTargetById %d "TX:/^%s/"`, id, plain)
	}
	return strings.Join(out, "\n")
}

// IsCopy reports whether a rule looks only at values that F12 guessed to be base64.
func IsCopy(id int) bool { _, is := rulepack.Original(id); return is }

// Named returns an event as if the rules had looked at the values themselves, with a word about how they were written. Exceptions
// for a rule and a value cover all of its forms, see decodedToo.
func Named(e attack.Event) attack.Event {
	// Each further condition of a rule leaves an entry without words.
	e.Rules = slices.DeleteFunc(slices.Clone(e.Rules), func(r attack.Rule) bool { return r.Message == "" && r.Target == "" })
	for i, r := range e.Rules {
		from, is := rulepack.Original(r.ID)
		if is {
			e.Rules[i].ID = from
		}
		name, found := strings.CutPrefix(r.Target, "TX:"+plain)
		if !found {
			name, found = strings.CutPrefix(r.Target, "TX:"+guessed)
		}
		if found {
			collection, key, _ := strings.Cut(strings.TrimPrefix(name, again), ":") // the last part of an address has no key
			if strings.EqualFold(collection, "REQUEST_COOKIES") {
				e.Rules[i].Value = attack.Hidden
			}
			e.Rules[i].Target, e.Rules[i].Message = strings.TrimSuffix(strings.ToUpper(collection)+":"+key, ":"), r.Message+" (in base64)"
		}
	}
	return e
}

// decodedToo extends an exception to the decoded forms of a value.
func decodedToo(rule int, targets []string) (out []string) {
	for _, t := range targets {
		if strings.HasPrefix(t, "ARGS") || strings.HasPrefix(t, "REQUEST_COOKIES") || t == "REQUEST_BASENAME" {
			out = append(out, fmt.Sprintf("ctl:ruleRemoveTargetById=%d;TX:%s%s", rule, plain, t),
				fmt.Sprintf("ctl:ruleRemoveTargetById=%d;TX:%s%s", rule, plain+again, t),
				fmt.Sprintf("ctl:ruleRemoveTargetById=%d;TX:%s%s", rule-rulepack.CopyOffset, guessed+again, t))
		}
	}
	return out
}
