package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

// Client is how f12 talks to its launcher.
type Client struct{ http *http.Client }

// NewClient connects to the launcher that uses runDir.
func NewClient(runDir string) *Client {
	return &Client{socketClient(filepath.Join(runDir, ControlSocket))}
}

func (c *Client) call(ctx context.Context, method, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, "http://launcher"+path, http.NoBody)
	if err != nil {
		return err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096)) // the status alone already says it failed
		return errors.New(strings.TrimSpace(string(body)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Status describes the running and the installed versions.
func (c *Client) Status(ctx context.Context) (*Status, error) {
	var s Status
	return &s, c.call(ctx, http.MethodGet, "/status", &s)
}

// Activate switches to an installed version. This process is stopped shortly afterwards.
func (c *Client) Activate(ctx context.Context, version string) error {
	return c.call(ctx, http.MethodPost, "/activate/"+version, nil)
}

// DismissAlert clears the notice about an undone update.
func (c *Client) DismissAlert(ctx context.Context) error {
	return c.call(ctx, http.MethodPost, "/dismiss-alert", nil)
}

// RestartEngine restarts Envoy, which interrupts traffic for a moment.
func (c *Client) RestartEngine(ctx context.Context) error {
	return c.call(ctx, http.MethodPost, "/restart-engine", nil)
}
