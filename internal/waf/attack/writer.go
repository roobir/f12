package attack

// The sending side. It runs inside Envoy, so it never waits: when F12 is away or too slow, events
// are counted instead of kept.

import (
	"context"
	"encoding/json"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/corazawaf/coraza/v3/experimental/plugins"
	"github.com/corazawaf/coraza/v3/experimental/plugins/plugintypes"
)

const (
	// WriterName selects this writer in SecAuditLogType.
	WriterName = "f12"
	separator  = "|" // in SecAuditLog
	queued     = 2000
	redial     = time.Second
	sendWithin = 5 * time.Second
)

// Target is the value of SecAuditLog for a site. trial is empty for the rules in use.
func Target(socket, site, trial string) string {
	return strings.Join([]string{socket, site, trial}, separator)
}

// Register makes the writer known to Coraza.
func Register() {
	plugins.RegisterAuditLogWriter(WriterName, func() plugintypes.AuditLogWriter { return &writer{} })
}

// writer serves one filter of a site; all share a line.
type writer struct {
	site  string
	trial string
	line  *line
}

func (w *writer) Init(c plugintypes.AuditLogConfig) error {
	parts := append(strings.Split(c.Target, separator), "", "")
	w.site, w.trial, w.line = parts[1], parts[2], lineTo(parts[0])
	return nil
}

func (w *writer) Close() error { return nil }
func (w *writer) Write(log plugintypes.AuditLog) error {
	if w.line == nil {
		return nil // only checking settings
	}
	e := describe(log)
	e.Site, e.Trial = w.site, w.trial
	w.line.send(e)
	return nil
}

var scoreRE = regexp.MustCompile(`Total Score: (\d+)`)

// Rules in these ranges only add up scores, or belong to F12.
func isBookkeeping(id int) bool { return id >= 949000 && id < 950000 || id >= 980000 || id < 200000 }

func describe(log plugintypes.AuditLog) *Event {
	t := log.Transaction()
	path, _, _ := strings.Cut(t.Request().URI(), "?")
	e := &Event{At: t.UnixTimestamp() / int64(time.Millisecond), Request: t.ID(), Client: t.ClientIP(), Host: t.ServerID(),
		Method: t.Request().Method(), Path: path, Blocked: t.IsInterrupted(), Rules: []Rule{}}
	for _, m := range log.Messages() {
		d := m.Data()
		if s := scoreRE.FindStringSubmatch(d.Msg()); s != nil && d.ID() >= 949000 {
			e.Score, _ = strconv.Atoi(s[1])
		}
		if isBookkeeping(d.ID()) || len(e.Rules) == maxRules {
			continue
		}
		r := Rule{ID: d.ID(), Message: d.Msg(), Severity: d.Severity().String()}
		r.Target, r.Value = matched(d.Data())
		e.Rules = append(e.Rules, r)
	}
	limited := e.Limited()
	return &limited
}

// line is the connection to F12.
type line struct {
	socket  string
	queue   chan *Event
	dropped atomic.Int64
}

var (
	linesMu sync.Mutex
	lines   = map[string]*line{}
)

func lineTo(socket string) *line {
	if socket == "" {
		return nil
	}
	linesMu.Lock()
	defer linesMu.Unlock()
	l := lines[socket]
	if l == nil {
		l = &line{socket: socket, queue: make(chan *Event, queued)}
		lines[socket] = l
		go l.run()
	}
	return l
}

func (l *line) send(e *Event) {
	select {
	case l.queue <- e:
	default:
		l.dropped.Add(1)
	}
}

func (l *line) run() {
	var conn net.Conn
	for e := range l.queue {
		e.Dropped = l.dropped.Swap(0)
		raw, err := json.Marshal(e)
		if err != nil {
			continue // cannot happen with strings and numbers
		}
		for sent := false; !sent; {
			if conn == nil {
				if conn, err = new(net.Dialer).DialContext(context.Background(), "unix", l.socket); err != nil {
					conn = nil
					time.Sleep(redial)
					continue
				}
			}
			_ = conn.SetWriteDeadline(time.Now().Add(sendWithin))
			if _, err = conn.Write(append(raw, '\n')); err != nil {
				_ = conn.Close()
				conn = nil
				continue
			}
			sent = true
		}
	}
}
