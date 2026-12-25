package launcher

// Readiness: f12 answers with one of these words on its ready socket. It must not depend on DNS,
// the internet or any other service, or an outage elsewhere would undo a good update.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"github.com/roobir/f12/internal/proc"
)

// Answers on the ready socket. Migrating asks the launcher for more patience.
const (
	StatusStarting  = "starting"
	StatusMigrating = "migrating"
	StatusReady     = "ready"
)

func (l *Launcher) readySocket() string { return filepath.Join(l.opt.RunDir, ReadySocket) }

// awaitReady waits for f12 to report ready. A running migration has its own, longer limit.
func (l *Launcher) awaitReady(ctx context.Context, p *proc.Process) error {
	client := socketClient(l.readySocket())
	began := time.Now()
	idleSince := began
	for {
		status := readiness(ctx, client)
		switch {
		case status == StatusReady:
			return nil
		case status == StatusMigrating && time.Since(began) > l.opt.MigrateWithin:
			return fmt.Errorf("the database migration took longer than %s", l.opt.MigrateWithin)
		case status == StatusMigrating:
			idleSince = time.Now()
		case time.Since(idleSince) > l.opt.ReadyWithin:
			return fmt.Errorf("it was not ready within %s", l.opt.ReadyWithin)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.Done():
			return fmt.Errorf("it stopped while starting: %w", p.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func readiness(ctx context.Context, c *http.Client) string {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://f12/ready", http.NoBody)
	if err != nil {
		return ""
	}
	res, err := c.Do(req)
	if err != nil {
		return "" // not listening yet
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64)) // a short read is simply not "ready"
	return string(body)
}

// Ready reports whether the f12 process behind runDir is serving; used by the health check.
func Ready(ctx context.Context, runDir string) bool {
	return readiness(ctx, socketClient(filepath.Join(runDir, ReadySocket))) == StatusReady
}
