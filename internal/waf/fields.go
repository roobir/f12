package waf

// Fields of a request that an app may fill with anything.

import (
	"regexp"
	"slices"
	"strings"
)

// selector names a field, or with a * all fields of that form.
func selector(name string) string {
	if !strings.Contains(name, "*") {
		return name
	}
	return "/^" + strings.ReplaceAll(regexp.QuoteMeta(name), `\*`, ".+") + "$/"
}

// ignore keeps the Core Rule Set from searching a field. Virtual patches still do: they look for one attack only.
func ignore(name string, collections ...string) string {
	out := make([]string, len(collections))
	for i, c := range collections {
		out[i] = "ctl:ruleRemoveTargetByTag=OWASP_CRS;" + c + ":" + selector(name)
	}
	return strings.Join(out, ",")
}

// headersWithout is the list of refused headers for the Core Rule Set, without the allowed ones.
func headersWithout(allowed ...string) string {
	var out []string
	for _, h := range restricted {
		if !slices.Contains(allowed, h) {
			out = append(out, "/"+h+"/")
		}
	}
	return "setvar:'tx.restricted_headers_basic=" + strings.Join(out, " ") + "'"
}
