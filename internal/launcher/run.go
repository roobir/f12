package launcher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/roobir/f12/internal/proc"
)

const lastRetry = 30 * time.Second

// Run keeps one f12 process alive until ctx ends.
func (l *Launcher) Run(ctx context.Context) {
	retry := l.opt.FirstRetry
	for ctx.Err() == nil {
		l.mu.Lock()
		b := l.choose()
		l.running, l.onTrial = binary{}, false // nothing is, until it reports ready
		l.mu.Unlock()
		started := time.Now()
		failure := l.serve(ctx, b)
		if failure == nil {
			retry = l.opt.FirstRetry
			continue
		}
		slog.Error("f12 stopped", "version", b.version.String(), "err", failure)
		if time.Since(started) > time.Minute {
			retry = l.opt.FirstRetry
		}
		select {
		case <-ctx.Done():
		case <-l.changed:
		case <-time.After(retry):
		}
		retry = min(retry*2, lastRetry)
	}
}

// serve runs one binary until it fails, is replaced or ctx ends. It returns why it ended badly.
func (l *Launcher) serve(ctx context.Context, b binary) error {
	trial := l.beginTrial(b)
	if trial > l.opt.MaxStarts {
		failure := fmt.Errorf("it stopped %d times shortly after starting", l.opt.MaxStarts)
		l.reject(b, failure)
		return failure
	}
	p, failure := l.start(b)
	if failure != nil {
		l.reject(b, failure)
		return failure
	}
	if failure = l.awaitReady(ctx, p); failure != nil {
		stopped := p.Stop(l.opt.StopWithin)
		if ctx.Err() != nil {
			l.forgetStart(b)
			return nil //nolint:nilerr // the container is stopping, so not being ready is no failure
		}
		l.reject(b, failure)
		return errors.Join(failure, stopped)
	}
	l.mu.Lock()
	l.running, l.onTrial = b, trial > 0
	l.mu.Unlock()
	slog.Info("f12 is ready", "version", b.version.String(), "from image", b.fromImage, "on trial", trial > 0)
	return l.watch(ctx, b, p, trial > 0)
}

func (l *Launcher) watch(ctx context.Context, b binary, p *proc.Process, trial bool) error {
	var passed <-chan time.Time
	if trial {
		passed = time.After(l.opt.Probation)
	}
	for {
		select {
		case <-ctx.Done():
			l.stop(b, p)
			return nil
		case <-l.changed:
			l.stop(b, p)
			return nil
		case <-p.Done():
			return p.Err()
		case <-passed:
			slog.Info("f12 passed its trial", "version", b.version.String())
			l.promote(b)
		}
	}
}

// stop ends a healthy process on purpose, which does not count against its trial.
func (l *Launcher) stop(b binary, p *proc.Process) {
	if err := p.Stop(l.opt.StopWithin); err != nil {
		slog.Warn("stopping f12", "err", err)
	}
	l.forgetStart(b)
}

// beginTrial counts a start and returns how often b was started on trial; 0 means it is known good.
func (l *Launcher) beginTrial(b binary) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state.KnownGood == b.id() || l.opt.UpdatesOff != "" {
		return 0
	}
	l.state.Starts[b.id()]++
	l.remember()
	return l.state.Starts[b.id()]
}

// forgetStart undoes beginTrial after a deliberate stop, which says nothing about the binary.
func (l *Launcher) forgetStart(b binary) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state.Starts[b.id()] > 0 {
		l.state.Starts[b.id()]--
		l.remember()
	}
}

func (l *Launcher) start(b binary) (*proc.Process, error) {
	path, loaded, err := load(b)
	if err != nil {
		return nil, err
	}
	defer loaded()
	_ = os.Remove(l.readySocket())           // an old process must not answer for the new one
	cmd := exec.Command(path, l.opt.Args...) //nolint:gosec,noctx // a verified binary or the one in the image; it is stopped with SIGTERM, not by a context
	cmd.Args[0] = "f12"
	cmd.Env, cmd.Stdout, cmd.Stderr = l.opt.Env, os.Stdout, os.Stderr
	return proc.Start(cmd)
}
