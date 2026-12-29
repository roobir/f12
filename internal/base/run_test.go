package base

import (
	"slices"
	"strings"
	"testing"
)

func TestOnlyKnownCommands(t *testing.T) {
	c := start(t, &fake{}, t.TempDir())
	for _, command := range []string{"install", "update;id", "../status"} {
		if Known(command) || c.Do(t.Context(), command) == nil {
			t.Errorf("%q was accepted", command)
		}
	}
	if Known(nightly) || (Client{"/nowhere"}).Status(t.Context()) != nil {
		t.Error("something is there that should not be")
	}
}

func TestRunReadsBothChannels(t *testing.T) {
	var said, told []string
	err := Run(t.Context(), []string{"sh", "-c", "echo out; echo err >&2; echo dlstatus:1:10.0:x >&3; exit 3"},
		func(l string) { said = append(said, l) }, func(l string) { told = append(told, l) })
	if err == nil || !slices.Equal(said, []string{"out", "err"}) || !slices.Equal(told, []string{"dlstatus:1:10.0:x"}) {
		t.Errorf("%v %v %v", err, said, told)
	}
}

func TestWhatAnotherHostSaysIsBounded(t *testing.T) {
	s := Status{System: strings.Repeat("ä", 300), Packages: make([]Package, 2*maxPackages), Job: &Job{Percent: 900, Log: make([]string, 2*maxLog)}}
	s.Clean()
	if len(s.System) > 200 || len(s.Packages) != maxPackages || s.Job.Percent != 100 || len(s.Job.Log) != maxLog {
		t.Errorf("%d %d %+v", len(s.System), len(s.Packages), s.Job.Percent)
	}
	empty := Status{Job: &Job{}}
	if empty.Clean(); empty.Packages == nil || empty.Job.Log == nil {
		t.Error("the interface expects lists")
	}
}
