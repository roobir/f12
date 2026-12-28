// Package probe asks the servers of a pool once, as the health check of Envoy will. Somebody who sets up a
// check sees at once what the servers answer, instead of a site that is down after publishing.
package probe

import (
	"context"
	"errors"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/roobir/f12/internal/live"
	"github.com/roobir/f12/internal/model"
)

// atOnce is how many servers are asked at the same time.
const atOnce = 10

// Result is what one server did.
type Result struct {
	Server  string `json:"server"`
	Problem string `json:"problem,omitempty"` // in the same words as a failed health check
	Status  int    `json:"status,omitempty"`  // of an HTTP answer
	Millis  int64  `json:"millis"`
}

// Pool asks every server that is not turned off. The configuration tells which name to ask for.
func Pool(ctx context.Context, c *model.Config, p model.Pool, m model.Monitor) []Result {
	out := []Result{}
	for _, s := range p.Members {
		if s.State != model.MemberOffline {
			out = append(out, Result{Server: net.JoinHostPort(s.Address, strconv.Itoa(s.Port))})
		}
	}
	a := asker{check: m, pool: p, host: m.Host, name: c.CheckName(m, p)}
	if a.host == "" {
		a.host = c.CheckHost(p)
	}
	var wait sync.WaitGroup
	free := make(chan struct{}, atOnce)
	for i := range out {
		wait.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			out[i].ask(ctx, a)
		})
	}
	wait.Wait()
	return out
}

// asker is what is the same for all servers.
type asker struct {
	check      model.Monitor
	pool       model.Pool
	host, name string // of the request, and for TLS
}

func (r *Result) ask(ctx context.Context, a asker) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(a.check.Timeout)*time.Second)
	defer cancel()
	start := time.Now()
	fault, err := a.ask(ctx, r)
	r.Millis = time.Since(start).Milliseconds()
	switch {
	case err != nil && (ctx.Err() != nil || errors.Is(err, os.ErrDeadlineExceeded)):
		fault = &live.Fault{Kind: live.FaultTimeout}
	case err != nil:
		r.Problem = reason(err)
		return
	}
	if fault != nil {
		r.Problem = fault.Words(a.check)
	}
}

func (a asker) ask(ctx context.Context, r *Result) (*live.Fault, error) {
	switch a.check.Kind {
	case "tcp":
		conn, err := a.dial(ctx, r.Server)
		if err != nil {
			return nil, err
		}
		return nil, conn.Close()
	case "grpc":
		return a.grpc(ctx, r.Server)
	}
	return a.http(ctx, r)
}

// reason is short: Go repeats the address, which the page shows already.
func reason(err error) string {
	var dns *net.DNSError
	var op *net.OpError
	switch {
	case errors.As(err, &dns):
		return "this name is not known to the DNS of F12"
	case errors.As(err, &op) && op.Op == "dial":
		return "no connection: " + op.Err.Error()
	}
	return "no connection: " + err.Error()
}
