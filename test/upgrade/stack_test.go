package upgrade

// Moving between one container and several, on the same data, and running a host elsewhere.

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/hosts"
)

// place runs another container of this test on the shared network.
func (r *rig) place(name, image string, args ...string) {
	r.t.Helper()
	all := append([]string{"run", "-d", "--name", name, "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--tmpfs", "/run/f12:mode=0700,uid=65532,gid=65532", "--network", os.Getenv("F12_NETWORK")}, args...)
	r.docker(append(all, image)...)
	r.t.Cleanup(func() {
		if r.t.Failed() {
			r.t.Logf("%s: %s", name, r.docker("logs", "--tail", "40", name))
		}
		r.docker("rm", "-f", "-v", name)
	})
}

func (r *rig) hostsAre(want string) {
	r.t.Helper()
	got := ""
	defer func() { r.t.Logf("hosts: %s", got) }()
	r.eventually("hosts to be "+want, func() bool {
		var list struct{ Hosts []hosts.View }
		if r.call("GET", "hosts", nil, &list) != nil {
			return false
		}
		words := []string{}
		for _, h := range list.Hosts {
			state := h.State
			if !h.Online || !h.EngineUp {
				state = "away"
			}
			words = append(words, h.Name+"="+state)
		}
		got = strings.Join(words, " ")
		return got == want
	})
}

func TestFromOneContainerToSeveralAndBack(t *testing.T) {
	control, data := os.Getenv("F12_CONTROL_IMAGE"), os.Getenv("F12_DATA_IMAGE")
	if control == "" || data == "" {
		t.Skip("F12_CONTROL_IMAGE and F12_DATA_IMAGE are not set")
	}
	base := strings.ToLower("f12-" + t.Name())
	volume, join := base+"-data", base+"-join"
	t.Cleanup(func() { dockerQuiet("volume", "rm", "-f", volume, join) }) // runs last, after the containers are gone
	r := start(t, "-v", volume+":/data")
	r.setUp()
	r.addSite("app.test")
	r.siteWorks("app.test")

	r.docker("stop", "-t", "40", r.name)
	r.docker("rm", r.name) // the volume has a name, so it stays
	r.docker("run", "-d", "--name", r.name, "--read-only", "--cap-drop", "ALL", "--tmpfs", "/run/f12:mode=0700,uid=65532,gid=65532",
		"--network", os.Getenv("F12_NETWORK"), "-e", "F12_UPDATE_SOURCE="+r.hostURL("/releases"),
		"-e", "F12_JOIN_DIR=/join", "-e", "F12_JOIN_ADDRESS="+r.name, "-v", volume+":/data", "-v", join+":/join", control)
	r.place(base+"-proxy", data, "-e", "F12_JOIN_CODE_FILE=/join/code", "-v", join+":/join:ro")
	r.public = base + "-proxy:8443"
	r.siteWorks("app.test") // the same site, without anyone doing anything
	r.hostsAre("beside-control=current")
	for _, name := range []string{r.name, base + "-proxy"} {
		r.eventually(name+" to be healthy", func() bool { return r.docker("inspect", "-f", "{{.State.Health.Status}}", name) == "healthy" })
	}

	var code struct{ Code string }
	if err := r.call("POST", "hosts", map[string]string{"name": "edge", "group": "default", "address": r.name}, &code); err != nil {
		t.Fatal(err)
	}
	r.place(base+"-edge", data, "-e", "F12_JOIN_CODE="+code.Code)
	r.hostsAre("beside-control=current edge=current")
	near := r.public
	r.public = base + "-edge:8443"
	r.siteWorks("app.test")

	r.protect()
	r.attacksAreBlocked("app.test", "edge")
	r.newRulesWork("app.test")

	stop := r.load("app.test") // on the edge, while control and the proxy beside it change
	r.docker("stop", "-t", "40", r.name)
	r.docker("restart", "-t", "40", base+"-proxy")
	time.Sleep(3 * time.Second)
	r.docker("start", r.name)
	r.hostsAre("beside-control=current edge=current")
	stop()
	r.public = near
	r.siteWorks("app.test") // it had restarted without a control host, and caught up

	r.docker("stop", "-t", "40", r.name)
	r.docker("rm", r.name)
	r.docker("run", "-d", "--name", r.name, "--network", os.Getenv("F12_NETWORK"), "-v", volume+":/data", os.Getenv("F12_IMAGE"))
	r.public = r.name + ":8443"
	r.siteWorks("app.test")
	r.hostsAre("=current beside-control=current edge=current") // even now the others follow
}
