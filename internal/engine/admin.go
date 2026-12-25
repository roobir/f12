package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

// maxAnswer is generous: a thousand pools need a few megabytes.
const maxAnswer = 64 << 20

// adminClient talks to an Envoy admin socket.
func adminClient(socket string) *http.Client {
	return &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socket)
		}}}
}

// Get reads a page of the admin interface.
func Get(ctx context.Context, socket, path string) (string, error) {
	return call(ctx, socket, http.MethodGet, path)
}

func call(ctx context.Context, socket, method, path string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, method, "http://envoy"+path, http.NoBody)
	if err != nil {
		return "", err
	}
	res, err := adminClient(socket).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer))
	if err == nil && res.StatusCode >= 400 {
		err = fmt.Errorf("envoy admin %s: %s", path, res.Status)
	}
	return string(body), err
}

// Ready reports whether an Envoy serves traffic, also while it is on standby.
func Ready(ctx context.Context, socket string) bool {
	up, _ := State(ctx, socket)
	return up
}

// State reports whether an Envoy serves traffic, and whether it is on standby.
func State(ctx context.Context, socket string) (up, standby bool) {
	body, _ := call(ctx, socket, http.MethodGet, "/ready") // on standby the status is 503
	standby = strings.HasPrefix(body, "DRAINING")
	return standby || strings.HasPrefix(body, "LIVE"), standby
}

// Standby makes the check of load balancers fail or succeed. Open connections are asked to move, but nothing is cut off.
func Standby(ctx context.Context, socket string, on bool) error {
	path := "/healthcheck/ok"
	if on {
		path = "/healthcheck/fail"
	}
	_, err := call(ctx, socket, http.MethodPost, path)
	return err
}

// leave fails the check of load balancers, and keeps serving until they have noticed.
func (e *Engine) leave(exited <-chan struct{}) {
	if err := Standby(context.Background(), e.AdminSocket(), true); err != nil {
		slog.Error("tell load balancers that this host stops", "err", err)
		return
	}
	select {
	case <-exited:
	case <-time.After(e.opt.StopDelay):
	}
}

// drain asks clients to move away (GOAWAY, Connection: close) and waits until nobody is left.
func drain(socket string, limit time.Duration, exited <-chan struct{}) {
	if _, err := call(context.Background(), socket, http.MethodPost, "/drain_listeners?graceful&skip_exit"); err != nil {
		return
	}
	deadline := time.After(limit)
	for {
		select {
		case <-exited:
			return
		case <-deadline:
			return
		case <-time.After(250 * time.Millisecond):
		}
		body, err := call(context.Background(), socket, http.MethodGet, "/stats?format=json&filter=^http.f12.downstream_rq_active$")
		if err != nil {
			return
		}
		var v struct{ Stats []struct{ Value int } }
		if json.Unmarshal([]byte(body), &v) == nil && len(v.Stats) == 1 && v.Stats[0].Value == 0 {
			return
		}
	}
}
