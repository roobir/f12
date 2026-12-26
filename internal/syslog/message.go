package syslog

// What a message looks like: RFC 5424 with the fields as structured data, or one JSON object.

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const (
	app      = "f12"
	facility = 16           // local0, like labber-pve
	dataID   = "f12@32473"  // 32473 is reserved for those without a number of their own
	maxValue = 1000         // of one field
	timeForm = time.RFC3339 // with milliseconds, see stamp
)

// Severities of syslog.
const (
	critical = 2
	warning  = 4
	notice   = 5
	info     = 6
)

type field struct {
	name  string
	value any // string, int, int64 or bool
}

// message is one entry. id names what happened, such as SITE_DOWN.
type message struct {
	at       time.Time
	severity int
	kind, id string
	text     string
	fields   []field
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func (m message) format(as, hostname string) []byte {
	if as == JSON {
		return m.json(hostname)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<%d>1 %s %s %s - %s [%s kind=%s", facility*8+m.severity, stamp(m.at), header(hostname, 255), app, header(m.id, 32), dataID, quote(m.kind))
	for _, f := range m.fields {
		if text := fmt.Sprint(f.value); text != "" {
			fmt.Fprintf(&b, " %s=%s", f.name, quote(text))
		}
	}
	b.WriteString("] " + clean(m.text))
	return []byte(b.String())
}

func (m message) json(hostname string) []byte {
	out := map[string]any{"ts": stamp(m.at), "app": app, "host": hostname, "severity": m.severity, "kind": m.kind, "id": m.id, "message": clean(m.text)}
	for _, f := range m.fields {
		if s, ok := f.value.(string); ok {
			if s == "" {
				continue
			}
			f.value = clean(s)
		}
		out[f.name] = f.value
	}
	raw, err := json.Marshal(out)
	if err != nil {
		panic(err) // strings, numbers and booleans always encode
	}
	return raw
}

// clean keeps a visitor from starting a new line, and so a new message, and limits the length.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, "�"))
	if r := []rune(s); len(r) > maxValue {
		return string(r[:maxValue]) + "…"
	}
	return s
}

var escape = strings.NewReplacer(`"`, `\"`, `\`, `\\`, `]`, `\]`)

func quote(s string) string { return `"` + escape.Replace(clean(s)) + `"` }

// header is for the parts before the fields: visible ASCII without spaces, "-" for nothing.
func header(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if r <= ' ' || r > '~' {
			return -1
		}
		return r
	}, s)
	if s == "" {
		return "-"
	}
	return s[:min(len(s), limit)]
}
