package launcher

// Compiled stand-ins for f12.

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "f12fakes")
	if err != nil {
		panic(err)
	}
	fakes.dir, fakes.built = dir, map[string]*sync.Once{}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func fake(t *testing.T, version, behaviour string) string {
	t.Helper()
	path := filepath.Join(fakes.dir, version+"-"+behaviour)
	fakes.Lock()
	once := fakes.built[path]
	if once == nil {
		once = &sync.Once{}
		fakes.built[path] = once
	}
	fakes.Unlock()
	once.Do(func() {
		cmd := exec.Command("go", "build", "-ldflags", "-X main.behaviour="+behaviour+" -X main.version="+version, "-o", path, "./testdata/fake")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("build fake: %v %s", err, out)
		}
	})
	return path
}
