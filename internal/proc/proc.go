// Package proc runs a child process and lets any number of callers wait for its end.
package proc

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// Process is a started child.
type Process struct {
	cmd  *exec.Cmd
	done chan struct{}
	err  error // set before done is closed
}

// Start runs cmd and reaps it when it exits.
func Start(cmd *exec.Cmd) (*Process, error) {
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &Process{cmd: cmd, done: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// Done is closed when the process has exited.
func (p *Process) Done() <-chan struct{} { return p.done }

// Err is the exit status; call it only after Done is closed.
func (p *Process) Err() error {
	if p.err == nil {
		return errors.New("it exited without an error")
	}
	return p.err
}

// Stop asks the process to end and kills it when it takes longer than grace.
func (p *Process) Stop(grace time.Duration) error {
	_ = p.cmd.Process.Signal(syscall.SIGTERM) // fails only if it has already exited
	select {
	case <-p.done:
		return nil
	case <-time.After(grace):
	}
	_ = p.cmd.Process.Kill()
	<-p.done
	return errors.New("it did not stop in time and was killed")
}

// Kill ends the process at once.
func (p *Process) Kill() error { return p.cmd.Process.Kill() }
