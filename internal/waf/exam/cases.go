package exam

import (
	"embed"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/corazawaf/coraza/v3/types"
)

// Attacks lists the kinds of attacks. All other kinds are ordinary requests.
var Attacks = []string{"sql", "script", "command", "file", "code"}

// Case is one request. A filter should stop it if its kind is one of Attacks, and nothing else.
type Case struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	About   string            `json:"about"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
	// App is the kind of app that gets such requests, as in model.SiteWAF. Empty is every app.
	App string `json:"app,omitempty"`
}

// Attack reports whether the filter should stop it.
func (c Case) Attack() bool { return slices.Contains(Attacks, c.Kind) }

// own.json and apps.json were written for F12. crs.json has one test for each rule of level 1 of the Core Rule Set,
// chosen by TestChoose; see there for its licence.
//
//go:embed own.json apps.json crs.json
var files embed.FS

// CasesFor returns the requests for a kind of app, attacks first.
func CasesFor(app string) []Case {
	return slices.DeleteFunc(slices.Clone(Cases()), func(c Case) bool { return c.App != "" && c.App != app })
}

// Cases returns every request, attacks first.
var Cases = sync.OnceValue(func() []Case {
	var out []Case
	for _, name := range []string{"own.json", "apps.json", "crs.json"} {
		var part []Case
		raw, err := files.ReadFile(name)
		if err == nil {
			err = json.Unmarshal(raw, &part)
		}
		if err != nil {
			panic(err) // it is part of the program, and tests read it
		}
		out = append(out, part...)
	}
	order := func(c Case) int {
		if i := slices.Index(Attacks, c.Kind); i >= 0 {
			return i
		}
		return len(Attacks)
	}
	slices.SortStableFunc(out, func(a, b Case) int { return order(a) - order(b) })
	return out
})

// AllHeaders returns the headers as a browser sends them.
func (c Case) AllHeaders(host string) map[string]string {
	out := map[string]string{"Host": host, "Accept": "text/html,application/json;q=0.9,*/*;q=0.8",
		"User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0"}
	if c.Body != "" {
		out["Content-Type"], out["Content-Length"] = "application/x-www-form-urlencoded", strconv.Itoa(len(c.Body))
	}
	for k, v := range c.Headers {
		if !strings.EqualFold(k, "Host") {
			out[k] = v
		}
	}
	return out
}

// send does what the module in Envoy does with a request, and reports whether the filter ended it.
func (c Case) send(tx types.Transaction, host string) (stopped bool) {
	tx.ProcessConnection("192.0.2.1", 40000, "127.0.0.1", 443)
	tx.ProcessURI(c.Path, c.Method, "HTTP/1.1")
	tx.SetServerName(host)
	for k, v := range c.AllHeaders(host) {
		tx.AddRequestHeader(k, v)
	}
	if tx.ProcessRequestHeaders() != nil {
		return true
	}
	if ended, _, err := tx.WriteRequestBody([]byte(c.Body)); ended != nil || err != nil {
		return true
	}
	ended, err := tx.ProcessRequestBody()
	return ended != nil || err != nil
}
