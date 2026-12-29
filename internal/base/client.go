package base

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client talks to the helper of this machine.
type Client struct{ Socket string }

// There reports whether this machine has a helper. In a container image there is none, and nothing to update.
func (c Client) There() bool {
	i, err := os.Stat(c.Socket)
	return err == nil && i.Mode()&os.ModeSocket != 0
}

// Status asks how the system is. It returns nil if there is no helper, or none that answers.
func (c Client) Status(ctx context.Context) *Status {
	if !c.There() {
		return nil
	}
	var s Status
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // a host that waits longer looks as if it was away
	defer cancel()
	if err := c.ask(ctx, http.MethodGet, "status", &s); err != nil {
		return nil
	}
	return &s
}

// Do starts a command. The ones that take a while go on after it returned.
func (c Client) Do(ctx context.Context, command string) error {
	if !c.There() {
		return errors.New("F12 cannot update the system here")
	}
	return c.ask(ctx, http.MethodPost, command, nil)
}

func (c Client) ask(ctx context.Context, method, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, "http://base/"+path, nil)
	if err != nil {
		return err
	}
	transport := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", c.Socket)
	}}
	res, err := (&http.Client{Transport: transport}).Do(req)
	if err != nil {
		return fmt.Errorf("the helper for the system does not answer: %w", err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return errors.New(strings.TrimSpace(string(raw)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}
