package agent

// Installing the version of F12 that the control host has. Its signature is checked here, and again by the
// launcher, which also undoes a version that does not work.

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/update"
)

// Updates installs versions on this host.
type Updates struct {
	Platform string
	// Install stores a version from a source and starts it. This process ends shortly afterwards.
	Install func(ctx context.Context, version string, get update.Source) error
	// Undone says why the last update was undone, or "".
	Undone func(ctx context.Context) string
}

// updating is what this host has done about versions from its control host.
type updating struct {
	mu             sync.Mutex
	busy           bool
	tried, problem string
}

func (a *Agent) updatesReport(ctx context.Context) *link.Updates {
	if a.opt.Updates == nil {
		return nil
	}
	a.updating.mu.Lock()
	defer a.updating.mu.Unlock()
	return &link.Updates{Platform: a.opt.Updates.Platform, Tried: a.updating.tried, Problem: a.updating.problem, Undone: a.opt.Updates.Undone(ctx)}
}

// update does what the control host asks for, once. An empty version means that it is not asking any more.
func (a *Agent) update(ctx context.Context, version string, c *client) {
	u := &a.updating
	u.mu.Lock()
	defer u.mu.Unlock()
	if a.opt.Updates == nil || u.busy || u.tried == version {
		return
	}
	if u.tried, u.problem = version, ""; version == "" {
		return
	}
	u.busy = true
	go func() {
		slog.Info("the control host has a new version of F12 for this host", "version", version)
		err := a.opt.Updates.Install(ctx, version, func(ctx context.Context, name string) (io.ReadCloser, error) { return c.file(ctx, version, name) })
		u.mu.Lock()
		defer u.mu.Unlock()
		if u.busy = false; err != nil {
			u.problem = err.Error()
			slog.Error("could not install the new version", "version", version, "err", err)
		}
	}()
}

// file opens one file of a version of F12.
func (c *client) file(ctx context.Context, version, name string) (io.ReadCloser, error) {
	res, err := c.do(ctx, http.MethodGet, link.UpdatePath+url.PathEscape(version)+"/"+name, nil)
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}
