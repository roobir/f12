package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The launcher runs as long as the container. If it imported F12 itself, it would need as much memory again.
func TestLauncherStaysSmall(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-tags", "no_fs_access", ".").Output()
	if err != nil {
		t.Skip("needs the go command: ", err)
	}
	for _, name := range []string{"app", "api", "auth", "compile", "store", "waf"} {
		if strings.Contains(string(out), "f12/internal/"+name+"\n") {
			t.Errorf("the launcher imports internal/%s", name)
		}
	}
}
