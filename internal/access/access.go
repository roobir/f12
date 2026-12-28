// Package access carries what visitors asked for from Envoy to the syslog export, and to the list of what CrowdSec blocks.
package access

import (
	"net/netip"
	"strings"
	"sync"
	"unicode/utf8"

	accesslogv3 "github.com/envoyproxy/go-control-plane/envoy/data/accesslog/v3"
	alsv3 "github.com/envoyproxy/go-control-plane/envoy/service/accesslog/v3"
	"google.golang.org/grpc"
)

// Request is one request with its answer. The path has no query, which may hold secrets.
type Request struct {
	At      int64  `json:"at"` // Unix milliseconds
	Request string `json:"request"`
	Client  string `json:"client"`
	Host    string `json:"host"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Status  int    `json:"status"`
	Bytes   int64  `json:"bytes"`
	Millis  int64  `json:"millis"`
	Agent   string `json:"agent,omitempty"`
	Reason  string `json:"reason,omitempty"` // how Envoy came to the answer
	// Listed is the ID of the site if the address is on the list of CrowdSec and the site minds.
	Listed string `json:"listed,omitempty"`
	// Blocked says that it was turned away for that; otherwise F12 is only watching.
	Blocked bool `json:"blocked,omitempty"`
}

// What Envoy notes about listed addresses. The prefix is that of the filter, see package compile.
const (
	Notes      = "envoy.filters.http.rbac"
	NotePrefix = "listed."
	BlockedKey = NotePrefix + "enforced_effective_policy_id"
	WatchedKey = NotePrefix + "shadow_effective_policy_id"
)

const (
	bufferSize = 20_000
	// MaxBatch is how many requests go to the control host at once.
	MaxBatch = 5000
	maxText  = 300
)

// Buffer keeps requests until somebody takes them. When it is full it counts what it loses.
type Buffer struct {
	// Also sees each request on its way in, even when the buffer is full. Set it before the first one.
	Also func([]Request)

	mu      sync.Mutex
	waiting []Request
	dropped int64
}

// Add never waits. dropped were lost before these.
func (b *Buffer) Add(dropped int64, requests ...Request) {
	if b.Also != nil && len(requests) > 0 {
		b.Also(requests)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	fits := min(len(requests), bufferSize-len(b.waiting))
	b.waiting = append(b.waiting, requests[:fits]...)
	b.dropped += dropped + int64(len(requests)-fits)
}

// Take removes up to limit requests, and the count of lost ones.
func (b *Buffer) Take(limit int) (requests []Request, dropped int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := min(limit, len(b.waiting))
	requests, dropped = b.waiting[:n:n], b.dropped
	b.waiting, b.dropped = b.waiting[n:], 0
	if len(b.waiting) == 0 {
		b.waiting = nil
	}
	return requests, dropped
}

// Register receives requests from the Envoy beside this process.
func (b *Buffer) Register(g *grpc.Server) {
	alsv3.RegisterAccessLogServiceServer(g, &receiver{to: b})
}

type receiver struct {
	alsv3.UnimplementedAccessLogServiceServer
	to *Buffer
}

func (r *receiver) StreamAccessLogs(stream alsv3.AccessLogService_StreamAccessLogsServer) error {
	for {
		m, err := stream.Recv()
		if err != nil {
			return err
		}
		entries := m.GetHttpLogs().GetLogEntry()
		out := make([]Request, 0, len(entries))
		for _, e := range entries {
			out = append(out, read(e))
		}
		r.to.Add(0, out...)
	}
}

func read(e *accesslogv3.HTTPAccessLogEntry) Request {
	c, q, a := e.GetCommonProperties(), e.GetRequest(), e.GetResponse()
	path := q.GetOriginalPath() // what the visitor sent, if a rule changed it
	if path == "" {
		path = q.GetPath()
	}
	path, _, _ = strings.Cut(path, "?")
	client := c.GetDownstreamRemoteAddress().GetSocketAddress().GetAddress()
	if addr, err := netip.ParseAddr(client); err == nil {
		client = addr.Unmap().String()
	}
	notes := c.GetMetadata().GetFilterMetadata()[Notes].GetFields()
	listed, blocked := notes[BlockedKey].GetStringValue(), true
	if listed == "" {
		listed, blocked = notes[WatchedKey].GetStringValue(), false
	}
	return Request{At: c.GetStartTime().AsTime().UnixMilli(), Request: q.GetRequestId(), Client: client,
		Host: q.GetAuthority(), Method: methodOf(e), Path: path, Status: int(a.GetResponseCode().GetValue()),
		Bytes: int64(min(a.GetResponseBodyBytes(), 1<<62)), Millis: c.GetTimeToLastDownstreamTxByte().AsDuration().Milliseconds(),
		Agent: q.GetUserAgent(), Reason: a.GetResponseCodeDetails(), Listed: listed, Blocked: blocked}.Limited()
}

func methodOf(e *accesslogv3.HTTPAccessLogEntry) string {
	if m := e.GetRequest().GetRequestMethod().String(); m != "METHOD_UNSPECIFIED" {
		return m
	}
	return ""
}

// Limited returns the request with short texts, as a visitor chooses most of them.
func (r Request) Limited() Request {
	for _, s := range []*string{&r.Request, &r.Client, &r.Host, &r.Method, &r.Path, &r.Agent, &r.Reason, &r.Listed} {
		if len(*s) > maxText {
			end := maxText
			for end > 0 && !utf8.RuneStart((*s)[end]) {
				end--
			}
			*s = (*s)[:end] + "…"
		}
	}
	return r
}
