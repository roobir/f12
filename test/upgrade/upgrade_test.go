// Package upgrade updates a real F12 container from inside, under load. It needs:
//
//	F12_IMAGE     an aio image of version 0.1.0 that trusts a test key
//	F12_NETWORK   the Docker network this test's own container is attached to
//	F12_RELEASES  a directory with signed releases 0.1.1 (good) and 0.1.2 (does not start)
//
// run.sh prepares all of that.
package upgrade

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestUpdateInsideTheContainer(t *testing.T) {
	r := start(t)
	r.setUp()
	r.addSite("app.test")
	r.siteWorks("app.test")
	if s := r.status(); s.Version != "0.1.0" || !s.Launcher.FromImage || s.Launcher.UpdatesOff != "" {
		t.Fatalf("before the update: %+v %+v", s, s.Launcher)
	}

	r.publishRelease("0.1.1")
	stop := r.load("app.test")
	r.install("0.1.1")
	r.eventually("version 0.1.1", func() bool { s := r.status(); return s != nil && s.Version == "0.1.1" })
	stop()
	if got := r.docker("exec", r.name, "f12", "version"); got != "0.1.1" {
		t.Errorf("docker exec runs f12 %s", got)
	}

	r.docker("restart", "-t", "40", r.name)
	r.eventually("version 0.1.1 after a restart", func() bool { s := r.status(); return s != nil && s.Version == "0.1.1" })
	r.siteWorks("app.test")

	r.publishRelease("0.1.2")
	stop = r.load("app.test")
	r.install("0.1.2")
	r.eventually("the return to 0.1.1", func() bool {
		s := r.status()
		return s != nil && s.Version == "0.1.1" && s.Launcher.Alert != nil && s.Launcher.Alert.Version == "0.1.2"
	})
	stop()
	t.Logf("alert shown to the administrator: %s", r.status().Launcher.Alert.Reason)
	t.Logf("memory: %s", r.docker("stats", "--no-stream", "--format", "{{.MemUsage}}", r.name))

	r.docker("stop", "-t", "40", r.name)
	if code := r.docker("inspect", "-f", "{{.State.ExitCode}}", r.name); code != "0" {
		t.Errorf("exit code %s after docker stop", code)
	}
}

func TestNoExecVolumeTurnsUpdatesOff(t *testing.T) {
	r := start(t, "--tmpfs", "/data:noexec,uid=65532,gid=65532,mode=0700")
	r.setUp()
	if s := r.status(); !strings.Contains(s.Launcher.UpdatesOff, "noexec") {
		t.Errorf("launcher status %+v", s.Launcher)
	}
}

func TestHardening(t *testing.T) {
	r := start(t)
	r.eventually("Docker to report healthy", func() bool { return r.docker("inspect", "-f", "{{.State.Health.Status}}", r.name) == "healthy" })
	plain := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := plain.Get("http://" + r.admin)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusTemporaryRedirect || !strings.HasPrefix(res.Header.Get("Location"), "https://") {
		t.Errorf("plain HTTP on the administration port: %s to %q", res.Status, res.Header.Get("Location"))
	}
	if out := r.docker("exec", r.name, "f12-launcher", "health"); out != "" {
		t.Errorf("health: %s", out)
	}
}
