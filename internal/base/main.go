package base

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Main is the helper as a program: "serve" for the service, "nightly" for the timer, and the other
// commands for the scripts of a container.
func Main(ctx context.Context, args []string) error {
	if len(args) == 1 && (args[0] == nightly || Known(args[0])) {
		return Client{Socket}.Do(ctx, args[0])
	}
	if len(args) != 1 || args[0] != "serve" {
		return errors.New("use serve, nightly, check, update, restart, automatic-on or automatic-off")
	}
	l, err := net.FileListener(os.NewFile(3, "socket")) // from systemd
	if err != nil {
		return errors.New("start f12-base.socket instead")
	}
	return (&Helper{Dir: os.Getenv("STATE_DIRECTORY"), Run: Run, Proc: "/proc", Release: "/etc/os-release"}).Serve(ctx, l)
}

// Run starts a program without a shell and with an environment of its own.
func Run(ctx context.Context, args []string, output, status func(line string)) error {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...) //nolint:gosec // see apt.go for all of them
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C.UTF-8", "DEBIAN_FRONTEND=noninteractive", "NEEDRESTART_SUSPEND=1", "HOME=/root"}
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) } // apt then ends in good order
	cmd.WaitDelay = time.Minute
	said, out, err := os.Pipe()
	if err != nil {
		return err
	}
	told, tell, err := os.Pipe()
	if err != nil {
		return errors.Join(err, said.Close(), out.Close())
	}
	cmd.Stdout, cmd.Stderr, cmd.ExtraFiles = out, out, []*os.File{tell}
	err = cmd.Start()
	_, _ = out.Close(), tell.Close() // the program has its own copies
	var reading sync.WaitGroup
	for from, to := range map[io.ReadCloser]func(string){said: output, told: status} {
		reading.Go(func() {
			defer from.Close()
			for s := bufio.NewScanner(from); s.Scan(); {
				to(s.Text())
			}
			_, _ = io.Copy(io.Discard, from) // after a line that is too long, or the program would wait for ever
		})
	}
	if err == nil {
		err = cmd.Wait()
		// Something that the program started may live on with a copy of the pipe, such as a service.
		done := make(chan struct{})
		go func() { reading.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		return err
	}
	reading.Wait()
	return err
}
