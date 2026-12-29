package base

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const plan = `Reading package lists...
Inst libc6 [2.41-12] (2.41-12+deb13u1 Debian-Security:13/stable-security, Debian:13.2/stable [amd64]) []
Inst tzdata [2025a-1] (2025b-1 Debian:13.2/stable [all])
Inst libnew1 (1.0-1 Debian:13.2/stable [amd64])
Conf libc6 (2.41-12+deb13u1 Debian-Security:13/stable-security [amd64])
`

// fake stands in for apt, and writes down what it is asked.
type fake struct {
	asked []string
	fail  string // the command that fails
	wait  chan struct{}
}

func (f *fake) run(_ context.Context, args []string, output, status func(string)) error {
	line := strings.Join(args, " ")
	f.asked = append(f.asked, line)
	if slices.Contains(args, "-s") {
		for l := range strings.Lines(plan) {
			output(l)
		}
		return nil
	}
	status("dlstatus:1:50.0000:Retrieving file 1 of 2")
	status("pmstatus:libc6:amd64:50.0000:Unpacking libc6 (amd64)")
	output("working on it")
	if f.wait != nil {
		<-f.wait
	}
	if f.fail != "" && strings.Contains(line, f.fail) {
		output("E: Could not resolve 'deb.debian.org'")
		return errors.New("exit status 100")
	}
	return nil
}

func start(t *testing.T, f *fake, dir string) Client {
	t.Helper()
	short, err := os.MkdirTemp("", "b") // the path of a socket cannot be long
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(short) })
	socket := filepath.Join(short, "s")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error)
	go func() {
		done <- (&Helper{Dir: dir, Run: f.run, Proc: "testdata/proc", Release: "testdata/os-release"}).Serve(ctx, l)
	}()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	return Client{socket}
}

func ended(t *testing.T, c Client) *Status {
	t.Helper()
	for range 200 {
		if s := c.Status(t.Context()); s != nil && s.Job != nil && !s.Job.Running() {
			return s
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the job does not end")
	return nil
}

func TestLoose(t *testing.T) {
	root := t.TempDir()
	h := &Helper{Root: root}
	write := func(name, text string) {
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o750), os.WriteFile(filepath.Join(root, name), []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	if h.loose() {
		t.Error("a virtual machine cannot be hardened, so there is no hint")
	}
	if write("run/systemd/container", "lxc"); !h.loose() {
		t.Error("a container that was never hardened")
	}
	if write("etc/apt/apt.conf.d/90f12", ""); h.loose() {
		t.Error("a hardened container")
	}
}

func TestUpdate(t *testing.T) {
	f, dir := &fake{wait: make(chan struct{})}, t.TempDir()
	c := start(t, f, dir)
	if s := c.Status(t.Context()); s == nil || s.System != "Debian GNU/Linux 13 (trixie)" || s.Job != nil || !slices.Equal(s.Stale, []string{"f12"}) {
		t.Fatalf("at first: %+v", s)
	}
	if err := c.Do(t.Context(), Update); err != nil {
		t.Fatal(err)
	}
	if err := c.Do(t.Context(), Check); err == nil || !strings.Contains(err.Error(), "still running") {
		t.Errorf("a second job: %v", err)
	}
	for range 200 {
		if s := c.Status(t.Context()); s.Job.Percent == 66 && s.Job.Doing == "Unpacking libc6 (amd64)" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(f.wait)
	s := ended(t, c)
	if s.Job.Problem != "" || s.Job.Percent != 100 || len(s.Packages) != 3 || s.Security() != 1 || s.Packages[0] != (Package{"libc6", "2.41-12", "2.41-12+deb13u1", true}) || s.Packages[2].From != "" {
		t.Errorf("afterwards: %+v %+v", s, s.Job)
	}
	if !strings.Contains(strings.Join(f.asked, "\n"), " upgrade --with-new-pkgs") {
		t.Errorf("asked %v", f.asked)
	}
	if again := start(t, &fake{}, dir).Status(t.Context()); len(again.Packages) != 3 || again.CheckedAt == 0 {
		t.Errorf("after a restart: %+v", again)
	}
}

func TestFailureSaysWhy(t *testing.T) {
	c := start(t, &fake{fail: " update"}, t.TempDir())
	if err := c.Do(t.Context(), Check); err != nil {
		t.Fatal(err)
	}
	if s := ended(t, c); !strings.Contains(s.Job.Problem, "Could not resolve") {
		t.Errorf("the problem is %q", s.Job.Problem)
	}
}

func TestNightlyInstallsOnlySecurityFixes(t *testing.T) {
	for _, on := range []bool{false, true} {
		f := &fake{}
		c := start(t, f, t.TempDir())
		if on {
			if err := c.Do(t.Context(), AutomaticOn); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.Do(t.Context(), nightly); err != nil {
			t.Fatal(err)
		}
		ended(t, c)
		asked := strings.Join(f.asked, "\n")
		if strings.Contains(asked, "install --only-upgrade --no-remove -- libc6") != on || strings.Contains(asked, "tzdata") {
			t.Errorf("automatic %v: %s", on, asked)
		}
	}
}
