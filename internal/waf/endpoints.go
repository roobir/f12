package waf

// Endpoints as firewall rules: which address a request is for, and whether that is one of the app. What each of them takes is in
// endpoint_rules.go.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/roobir/f12/internal/model"
)

// Numbers of rules. The Core Rule Set has none of these. Each endpoint has a block of its own, and the first block is for all.
const (
	firstEndpointRule = 600_000
	perEndpoint       = 590
)

// Values of tx.f12_ep beside the numbers of endpoints. The engine would take a minus for a subtraction.
const (
	noAddress = 1001
	noMethod  = 1002
	preflight = 1003 // a browser asks whether another site may use the address
)

// refusal ends a request, or only reports it. The filter reports a rule when "deny" is in it, see package patch.
func refusal(block bool) (action, last string) {
	if block {
		return "deny,status:403,severity:2", ",ctl:ruleEngine=On" // also on a site that is learning
	}
	return "pass,tag:'deny',severity:2", ""
}

const found = "logdata:'Matched Data: %{MATCHED_VAR} found within %{MATCHED_VAR_NAME}: %{MATCHED_VAR}'"

// endpoints returns the rules for the list of a site, and the methods and types that the Core Rule Set has to let through.
// They come before those rules, which still search everything.
func endpoints(s model.Site, l *model.EndpointList, schemas string) (rules, methods []string) {
	if l == nil {
		return nil, nil
	}
	block := s.WAF.Endpoints == model.PatchBlock
	action, last := refusal(block)
	add := func(id int, what, actions string) {
		rules = append(rules, fmt.Sprintf(`%s "id:%d,%s"`, what, id, actions))
	}
	add(firstEndpointRule, "SecAction", fmt.Sprintf("phase:1,pass,nolog,noauditlog,t:none,setvar:tx.f12_ep=%d", noAddress))
	spellings := otherSpellings(l.Endpoints)
	for _, same := range addresses(l.Endpoints) {
		for _, i := range same {
			if x, has := spellings[i]; has {
				rules = append(rules, x.rule(ruleOf(i)+perEndpoint-1, fmt.Sprintf("setvar:tx.f12_ep=%d", noAddress)))
			}
		}
		marks := map[string]int{} // GET /orders/{number} and DELETE /orders/{text} can both be meant
		for _, i := range same {
			if m := address(l.Endpoints[i]); marks[m.key()] == 0 {
				marks[m.key()] = ruleOf(i)
				rules = append(rules, m.rule(ruleOf(i), fmt.Sprintf("setvar:tx.f12_ep=%d,setvar:tx.f12_path%d=1", noMethod, ruleOf(i))))
			}
		}
		for _, i := range same {
			e := l.Endpoints[i]
			rules = append(rules, fmt.Sprintf(`SecRule TX:f12_path%d "@eq 1" "id:%d,phase:1,pass,nolog,noauditlog,t:none,chain"`, marks[address(e).key()], ruleOf(i)+1),
				fmt.Sprintf(`  SecRule REQUEST_METHOD "@rx ^(?:%s)$" "t:none,setvar:tx.f12_ep=%d"`, strings.Join(withHead(e.Methods), "|"), i))
			methods = append(methods, e.Methods...)
		}
	}
	// The app could read another path than F12.
	add(firstEndpointRule+4, `SecRule REQUEST_FILENAME "@rx (?:^|[/\x5c])\.\.?(?:[/\x5c;]|$)|[\x00-\x1f\x5c]|%(?i:2e|2f|5c)"`, fmt.Sprintf("phase:1,pass,nolog,noauditlog,t:none,setvar:tx.f12_ep=%d", noAddress))
	rules = append(rules,
		fmt.Sprintf(`SecRule TX:f12_ep "@eq %d" "id:%d,phase:1,pass,nolog,noauditlog,t:none,chain"`, noMethod, firstEndpointRule+1),
		`  SecRule REQUEST_METHOD "@streq OPTIONS" "t:none,chain"`,
		`    SecRule &REQUEST_HEADERS:Origin "@eq 1" "t:none,chain"`,
		fmt.Sprintf(`      SecRule &REQUEST_HEADERS:Access-Control-Request-Method "@eq 1" "t:none,setvar:tx.f12_ep=%d"`, preflight),
		fmt.Sprintf(`SecRule TX:f12_ep "@eq %d" "id:%d,phase:1,pass,nolog,noauditlog,t:none,chain"`, preflight, firstEndpointRule+5), // it never brings content
		fmt.Sprintf(`  SecRule REQUEST_HEADERS:Content-Length|REQUEST_HEADERS:Transfer-Encoding "!@rx ^0*$" "t:none,setvar:tx.f12_ep=%d"`, noMethod))
	for i, c := range []struct {
		state    int
		variable string
		text     string
	}{{noAddress, "REQUEST_FILENAME", "This address is not in the list of endpoints"}, {noMethod, "REQUEST_METHOD", "This method is not in the list for this address"}} {
		rules = append(rules, fmt.Sprintf(`SecRule TX:f12_ep "@eq %d" "id:%d,phase:1,%s,t:none,msg:'%s',%s,chain"`, c.state, firstEndpointRule+2+i, action, c.text, found),
			fmt.Sprintf(`  SecRule %s "@unconditionalMatch" "t:none%s"`, c.variable, last))
	}
	for i, e := range l.Endpoints {
		rules = append(rules, endpointRules(i, e, block && !e.Learning, l, schemas)...)
	}
	slices.Sort(methods)
	return rules, slices.Compact(methods)
}

// IsEndpointRule reports whether a rule belongs to a list of endpoints.
func IsEndpointRule(id int) bool {
	return id >= firstEndpointRule && id < firstEndpointRule+(model.MaxEndpoints+1)*perEndpoint
}

func ruleOf(endpoint int) int { return firstEndpointRule + (endpoint+1)*perEndpoint }

// withHead also allows to ask for the headers of a page alone, as every web server does.
func withHead(methods []string) []string {
	if slices.Contains(methods, "GET") && !slices.Contains(methods, "HEAD") {
		return append(slices.Clone(methods), "HEAD")
	}
	return methods
}
