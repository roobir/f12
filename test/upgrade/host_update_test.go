package upgrade

// A host without administration takes the version of its control host, under load.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/hosts"
)

// passTrial says that a version on trial has passed, instead of waiting for ten minutes.
func (r *rig) passTrial(version string) {
	r.t.Helper()
	r.docker("stop", "-t", "40", r.name)
	file := filepath.Join(r.t.TempDir(), "state.json")
	r.docker("cp", r.name+":/data/bin/state.json", file)
	raw, err := os.ReadFile(file)
	if err != nil {
		r.t.Fatal(err)
	}
	state := map[string]any{}
	if err := json.Unmarshal(raw, &state); err != nil {
		r.t.Fatal(err)
	}
	starts, _ := state["starts"].(map[string]any)
	for id := range starts {
		if strings.HasPrefix(id, version+"+") {
			state["knownGood"] = id
		}
	}
	if raw, err = json.Marshal(state); err != nil {
		r.t.Fatal(err)
	}
	if err := errors.Join(os.WriteFile(file, raw, 0o600), os.Chmod(file, 0o666)); err != nil { // read by another user in the container
		r.t.Fatal(err)
	}
	r.docker("cp", file, r.name+":/data/bin/state.json")
	r.docker("start", r.name)
}

func TestAHostTakesTheVersionOfItsControlHost(t *testing.T) {
	data := os.Getenv("F12_DATA_IMAGE")
	if data == "" {
		t.Skip("F12_DATA_IMAGE is not set")
	}
	r := start(t)
	r.setUp()
	r.addSite("app.test")
	var code struct{ Code string }
	if err := r.call("POST", "hosts", map[string]string{"name": "edge", "group": "default", "address": r.name}, &code); err != nil {
		t.Fatal(err)
	}
	edge := r.name + "-edge"
	r.place(edge, data, "-e", "F12_JOIN_CODE="+code.Code)
	r.hostsAre("=current edge=current")

	r.publishRelease("0.1.1")
	r.install("0.1.1")
	r.eventually("version 0.1.1", func() bool { s := r.status(); return s != nil && s.Version == "0.1.1" })
	view := func() (v hosts.View) {
		var list struct{ Hosts []hosts.View }
		if r.call("GET", "hosts", nil, &list) == nil {
			for _, h := range list.Hosts {
				if h.Name == "edge" {
					v = h
				}
			}
		}
		return v
	}
	r.eventually("the update to be offered", func() bool { return view().Update == hosts.UpdateReady })
	ask := map[string][]string{"ids": {view().ID}}
	if err := r.call("POST", "hosts/update", ask, nil); err == nil {
		t.Error("a version on trial must not go to other hosts")
	}
	r.passTrial("0.1.1")
	r.eventually("the edge to be back", func() bool { return view().Update == hosts.UpdateReady })

	r.public = edge + ":8443"
	stop := r.load("app.test")
	r.must("POST", "hosts/update", ask)
	r.eventually("version 0.1.1 on the edge", func() bool {
		v := view()
		return v.Version == "0.1.1" && v.Online && v.EngineUp && v.UpdateProblem == ""
	})
	stop()
	if got := r.docker("exec", edge, "f12", "version"); got != "0.1.1" {
		t.Errorf("the edge runs %s", got)
	}
	r.siteWorks("app.test")
}
