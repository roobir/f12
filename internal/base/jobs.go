package base

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type job struct {
	h   *Helper
	ctx context.Context
}

// run starts one program and follows it. Its last words explain a failure.
func (j *job) run(args []string) error {
	last := ""
	err := j.h.Run(j.ctx, args, func(line string) {
		if line = strings.TrimSpace(line); line == "" {
			return
		}
		last = line
		j.h.mu.Lock()
		defer j.h.mu.Unlock()
		at := j.h.know.Job
		at.Log = append(at.Log, clip(line, maxLine))
		at.Log = at.Log[max(0, len(at.Log)-maxLog):]
	}, func(line string) {
		if percent, doing, ok := progress(line); ok {
			j.h.mu.Lock()
			defer j.h.mu.Unlock()
			// Looking and installing count on their own. A bar that goes back would only worry people.
			j.h.know.Job.Percent, j.h.know.Job.Doing = max(percent, j.h.know.Job.Percent), doing
		}
	})
	if j.ctx.Err() != nil {
		return errors.New("it took too long, and was stopped")
	}
	if err != nil {
		return fmt.Errorf("%s: %w: %s", args[0], err, last)
	}
	return nil
}

func (h *Helper) check(j *job) error {
	if err := j.run(refresh); err != nil {
		return err
	}
	return h.look(j)
}

// look finds out which updates there are, without the internet.
func (h *Helper) look(j *job) error {
	var plan strings.Builder
	if err := h.Run(j.ctx, simulate, func(line string) { plan.WriteString(line + "\n") }, func(string) {}); err != nil {
		return fmt.Errorf("look for updates: %w", err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.know.Packages, h.know.CheckedAt = parse(plan.String()), time.Now().Unix()
	return nil
}

func (h *Helper) update(j *job) error {
	if err := j.run(repair); err != nil {
		return err
	}
	if err := j.run(refresh); err != nil {
		return err
	}
	return h.install(j, upgrade)
}

// install runs apt, and then looks again: also after a failure, as a part may be installed.
func (h *Helper) install(j *job, command []string) error {
	h.mu.Lock()
	h.know.Job.Percent = 0
	h.mu.Unlock()
	return errors.Join(j.run(command), h.look(j), j.run(tidy), h.refresh(j))
}

// refresh restarts services on old files, unless visitors, other hosts or this helper would notice.
func (h *Helper) refresh(j *job) error {
	var units []string
	for _, name := range stale(h.Proc) {
		if !slices.Contains([]string{"f12", "f12-base", "keepalived", "dbus", "systemd-logind"}, name) {
			units = append(units, name+".service")
		}
	}
	if len(units) == 0 {
		return nil
	}
	return j.run(append([]string{"systemctl", "try-restart", "--"}, units...))
}

// nightly is what the timer asks for.
func (h *Helper) nightly(j *job) error {
	if err := h.check(j); err != nil {
		return err
	}
	h.mu.Lock()
	var fixes []Package
	for _, p := range h.know.Packages {
		if p.Security && h.know.Automatic {
			fixes = append(fixes, p)
		}
	}
	h.mu.Unlock()
	if len(fixes) == 0 {
		return nil
	}
	if err := j.run(repair); err != nil {
		return err
	}
	return h.install(j, only(fixes))
}

func (h *Helper) restart(j *job) error {
	select { // the answer to whoever asked should still arrive
	case <-time.After(time.Second):
	case <-j.ctx.Done():
	}
	return j.run([]string{"systemctl", "reboot"})
}
