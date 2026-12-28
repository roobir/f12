// Package engine runs Envoy: starts it, restarts it after a crash and drains it on shutdown.
// Envoy and the WAF module only change with the container image, so there is no in-place upgrade.
package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/roobir/f12/internal/proc"
)

const (
	// XDSSocket is the name of the socket in the run directory where Envoy gets its configuration.
	XDSSocket = "xds.sock"
	// LocalNode is the node name of the Envoy that runs beside the control plane.
	LocalNode = "local"
)

// Options describe how to run Envoy.
type Options struct {
	Envoy       string // path to the binary
	ModuleDir   string // directory holding libf12waf.so; may be empty
	RunDir      string // sockets and bootstrap, on tmpfs
	XDSSocket   string
	Node        string
	BaseID      int           // distinguishes Envoys that share a host
	Concurrency int           // worker threads; 0 lets Envoy choose
	StopDelay   time.Duration // how long load balancers need to notice that this host stops
	Drain       time.Duration
}

// Engine owns the Envoy process.
type Engine struct {
	opt Options

	mu      sync.Mutex
	current *proc.Process
}

// New prepares an engine; nothing runs until Run.
func New(opt Options) *Engine { return &Engine{opt: opt} }

const (
	firstRetry, lastRetry = time.Second, 30 * time.Second
	stableAfter           = time.Minute // a longer run than this resets the retry delay
	killAfter             = 5 * time.Second
)

// AdminSocket is Envoy's admin interface. It has no authentication, so it only exists as a
// socket inside the container.
func (e *Engine) AdminSocket() string { return AdminSocket(e.opt.RunDir) }

// AdminSocket is the admin socket path for a run directory.
func AdminSocket(runDir string) string { return filepath.Join(runDir, "envoy-admin.sock") }

// HealthLog is where Envoy writes why servers fail their health check. Package live reads it and keeps it short.
func HealthLog(runDir string) string { return filepath.Join(runDir, "health.log") }

// Run keeps Envoy running until ctx ends, then drains and stops it.
func (e *Engine) Run(ctx context.Context) error {
	retry := firstRetry
	for {
		p, err := e.start()
		if err != nil {
			return err
		}
		started := time.Now()
		select {
		case <-ctx.Done():
			e.leave(p.Done())                             //nolint:contextcheck // as below
			drain(e.AdminSocket(), e.opt.Drain, p.Done()) //nolint:contextcheck // ctx has just ended; draining has its own limit
			return p.Stop(killAfter)
		case <-p.Done():
		}
		if time.Since(started) > stableAfter {
			retry = firstRetry
		}
		slog.Error("Envoy stopped unexpectedly; restarting", "err", p.Err(), "in", retry)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(retry):
		}
		retry = min(retry*2, lastRetry)
	}
}

func (e *Engine) start() (*proc.Process, error) {
	raw, err := bootstrap(e.opt, e.AdminSocket())
	if err != nil {
		return nil, err
	}
	config := filepath.Join(e.opt.RunDir, "envoy.json")
	if err := os.WriteFile(config, raw, 0o600); err != nil {
		return nil, err
	}
	_ = os.Remove(e.AdminSocket()) // left behind by a crash; Envoy refuses to reuse it
	args := []string{"-c", config, "--base-id", strconv.Itoa(e.opt.BaseID), "--disable-hot-restart", "--log-level", "warn",
		"--drain-time-s", strconv.Itoa(int(e.opt.Drain.Seconds()))}
	if e.opt.Concurrency > 0 {
		args = append(args, "--concurrency", strconv.Itoa(e.opt.Concurrency))
	}
	cmd := exec.Command(e.opt.Envoy, args...) //nolint:gosec,noctx // the path comes from the image; Run drains Envoy instead of killing it with a context
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	// The Go-based WAF module shares pointers with Envoy; Go's cgo pointer check would abort the
	// whole process on the first request. Envoy gets nothing else from F12's environment.
	cmd.Env = []string{"GODEBUG=cgocheck=0", "ENVOY_DYNAMIC_MODULES_SEARCH_PATH=" + e.opt.ModuleDir}
	p, err := proc.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("start Envoy: %w", err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.current = p
	return p, nil
}

// Restart ends Envoy abruptly; Run then starts it again.
func (e *Engine) Restart() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.current == nil {
		return errors.New("the engine is not running")
	}
	return e.current.Kill()
}
