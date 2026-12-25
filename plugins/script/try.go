package script

import (
	_ "embed"
	"encoding/hex"
	"fmt"
	"strings"
)

//go:embed try.lua
var try string

const marker = "f12-result "

// Header is one header of a request or an answer. Envoy's own, such as :path, are among them.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Result is what a script did with an example.
type Result struct {
	// Problem is why the script did not run to its end. While it cannot even be read, all else is empty.
	Problem  string   `json:"problem,omitempty"`
	Request  []Header `json:"request,omitempty"`  // that the app would get
	Response []Header `json:"response,omitempty"` // that the visitor would get
	Answer   []Header `json:"answer,omitempty"`   // of the script itself, instead of the app
	Body     string   `json:"body,omitempty"`     // of that answer
	Logs     []Header `json:"logs,omitempty"`     // level and text
}

// Try returns a program that runs one script on an example and always ends with an error, which Read
// turns into the result.
func Try(s Source, request, response []Header) string {
	return Join([]Source{s}) + "\n" + try + "\nfinish(" + table(request) + ", " + table(response) + ")\n"
}

func table(headers []Header) string {
	var out strings.Builder
	out.WriteByte('{')
	for _, h := range headers {
		fmt.Fprintf(&out, "{%s, %s},", quote(strings.ToLower(h.Name)), quote(h.Value))
	}
	out.WriteByte('}')
	return out.String()
}

// Read understands the message with which a trial ended.
func Read(message string) Result {
	_, encoded, found := strings.Cut(message, marker)
	if !found {
		return Result{Problem: strings.TrimSpace(message)}
	}
	parts := strings.Split(strings.TrimSpace(encoded), ".")
	for i, p := range parts {
		raw, _ := hex.DecodeString(p) // a damaged part is shown empty
		parts[i] = strings.ToValidUTF8(string(raw), "?")
	}
	var r Result
	for i := 0; i+2 < len(parts); i += 3 {
		h := Header{Name: parts[i+1], Value: parts[i+2]}
		switch parts[i] {
		case "request":
			r.Request = append(r.Request, h)
		case "response":
			r.Response = append(r.Response, h)
		case "answer":
			r.Answer = append(r.Answer, h)
		case "body":
			r.Body = h.Value
		case "log":
			r.Logs = append(r.Logs, h)
		case "failed":
			r.Problem = h.Value
		}
	}
	return r
}
