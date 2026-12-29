package agent

// The system below F12 on this host, which a helper with more rights updates.

import (
	"context"
	"log/slog"

	"github.com/roobir/f12/internal/base"
)

// tend passes a command on. The next reports say how it goes.
func (a *Agent) tend(ctx context.Context, command string) {
	if !base.Known(command) { // also "", which is the usual answer
		return
	}
	slog.Info("the control host asks for something about the system of this host", "command", command)
	if err := a.opt.Base.Do(ctx, command); err != nil {
		slog.Error("pass on a command for the system", "command", command, "err", err)
	}
}
