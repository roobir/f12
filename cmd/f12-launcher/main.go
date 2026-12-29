// Command f12-launcher is PID 1 of every F12 container. It runs Envoy and the newest trustworthy
// f12 side by side, so that updating f12 never touches traffic. Installed as "f12" it runs the
// active f12 version instead, which is what `docker exec <container> f12 ...` should do.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/roobir/f12/internal/base"
	"github.com/roobir/f12/internal/engine"
	"github.com/roobir/f12/internal/launcher"
)

func main() {
	if err := run(); err != nil {
		slog.Error("f12-launcher stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 2 && os.Args[1] == "base" && filepath.Base(os.Args[0]) != "f12" { // systemd starts it as root, without F12's settings
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer stop()
		return base.Main(ctx, os.Args[2:])
	}
	c, err := fromEnv()
	if err != nil {
		return err
	}
	if filepath.Base(os.Args[0]) == "f12" {
		return launcher.Exec(c.launcher, os.Args[1:])
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	command := "run"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "run":
		return c.run(ctx)
	case "health": // for Docker's HEALTHCHECK, which has no shell or curl to work with
		if !launcher.Ready(ctx, c.launcher.RunDir) || (c.withEngine && !engine.Ready(ctx, engine.AdminSocket(c.launcher.RunDir))) {
			return errors.New("not ready")
		}
		return nil
	case "reset": // the way back to the image's version
		return launcher.Reset(c.launcher.BinDir)
	}
	return fmt.Errorf("unknown command %q; use run, health or reset", command)
}
