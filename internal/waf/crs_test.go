package waf

// Replays the tests of the Core Rule Set. They answer two questions: do the rules find what they
// should with F12's settings, and does RE2 agree with Go's own engine on every single request.

import (
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/corazawaf/coraza/v3"
	"github.com/corazawaf/coraza/v3/experimental"
	"github.com/corazawaf/coraza/v3/types"
	"golang.org/x/sync/errgroup"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/waf/attack"
)

// strictest turns on every rule and all optional limits, without blocking.
const strictest = `SecAction "id:100900,phase:1,t:none,nolog,noauditlog,setvar:tx.crs_validate_utf8_encoding=1,setvar:tx.arg_name_length=100,` +
	`setvar:tx.arg_length=400,setvar:tx.total_arg_length=64000,setvar:tx.max_num_args=255,setvar:tx.max_file_size=64100,setvar:tx.combined_file_sizes=65535"`

func (in ftwInput) send(w coraza.WAF) []int {
	tx := w.NewTransaction()
	defer tx.Close()
	method, version := in.Method, in.Version
	if method == "" {
		method = "GET"
	}
	if version == "" {
		version = "HTTP/1.1"
	}
	tx.ProcessConnection("127.0.0.1", 1234, "127.0.0.1", 80)
	tx.ProcessURI(in.URI, method, version)
	has := map[string]bool{}
	for k, v := range in.Headers {
		has[strings.ToLower(k)] = true
		tx.AddRequestHeader(k, v)
	}
	if in.Data != "" && (in.Autocomplete == nil || *in.Autocomplete) {
		if !has["content-type"] {
			tx.AddRequestHeader("Content-Type", form)
		}
		if !has["content-length"] {
			tx.AddRequestHeader("Content-Length", strconv.Itoa(len(in.Data)))
		}
	}
	tx.ProcessRequestHeaders()
	_, _, _ = tx.WriteRequestBody([]byte(in.Data))
	_, _ = tx.ProcessRequestBody()
	ids := []int{}
	for _, m := range tx.MatchedRules() {
		ids = append(ids, m.Rule().ID())
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// replay sends every request and returns the rules that matched.
func replay(t *testing.T, directives string, cases []ftwCase) [][]int {
	t.Helper()
	var logged atomic.Int64
	w, err := coraza.NewWAF(coraza.NewWAFConfig().WithDirectives(directives).WithErrorCallback(func(m types.MatchedRule) {
		if logged.Add(1) == 1 {
			t.Errorf("rule %d writes requests to the container log", m.Rule().ID())
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	defer w.(experimental.WAFCloser).Close() // the next engine must not find patterns of this one in Coraza's cache
	out := make([][]int, len(cases))
	var group errgroup.Group
	group.SetLimit(max(1, runtime.GOMAXPROCS(0)/2))
	for i, c := range cases {
		group.Go(func() error { out[i] = c.in.send(w); return nil })
	}
	_ = group.Wait() // nothing returns an error
	return out
}

// different lists the tests that F12 does not follow, and why.
var different = map[string]string{
	"911100-6":  "F12 allows DELETE",
	"911100-8":  "F12 allows PUT",
	"920420-14": "F12 allows text/plain; its body is inspected",
	"920420-15": "F12 allows text/plain; its body is inspected",
	"920420-17": "F12 allows application/octet-stream",
	"920181-1":  "Apache removes Content-Length here, Envoy refuses the request",
	"920430-5":  "a request without a version does not get past Envoy",
	"920640-5":  "the test client of the rule set always sends Content-Length",
	"921140-1":  "a line break in a header does not get past Envoy",
	"932120-7":  "tests the default; F12 inspects XML attributes",
}

func without(list, other []int) []int {
	return slices.DeleteFunc(slices.Clone(list), func(id int) bool { return slices.Contains(other, id) })
}

func TestCoreRuleSetRegression(t *testing.T) {
	cases := ftwCases(t)
	if testing.Short() { // with the race detector: it needs parallel requests, not every request, and is 17 times slower
		few := cases[:0]
		for i := 0; i < len(cases); i += 20 {
			few = append(few, cases[i])
		}
		cases = few
	}
	directives := strictest + "\n" + Directives(site(model.WAFLearn), model.WAFProfile{Paranoia: 4, Threshold: 5, BodyKB: 512}, rules(t))
	// Coraza's own writer takes the target for the name of a file.
	own := strings.NewReplacer("SecAuditLogType f12", "", "SecAuditLog "+attack.Target("", "s", ""), "SecAuditLog "+os.DevNull)
	reference := replay(t, own.Replace(directives), cases)
	Register()
	found, wrong := replay(t, directives, cases), []string{}
	for i, c := range cases {
		// Rule 942460 (level 3) counts symbols. Byte by byte, a letter that is not Latin is several.
		more := without(without(found[i], reference[i]), []int{942460})
		if missed := without(reference[i], found[i]); len(missed)+len(more) > 0 {
			t.Errorf("%s: the engines disagree, only Go %v, only RE2 %v", c.name, missed, more)
		}
		matched := func(id int) bool { return slices.Contains(found[i], id) }
		if slices.ContainsFunc(c.not, matched) || slices.ContainsFunc(c.expect, func(id int) bool { return !matched(id) }) {
			wrong = append(wrong, c.name)
			if _, known := different[c.name]; !known && !strings.HasPrefix(c.name, "9016") { // 9016xx need settings of the test server
				t.Errorf("%s: expected %v and not %v, found %v", c.name, c.expect, c.not, found[i])
			}
		}
	}
	t.Logf("%d requests, %d not as the rule set expects: %v", len(cases), len(wrong), wrong)
}
