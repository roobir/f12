package launcher

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/roobir/f12/internal/release"
)

const testEngine = "e1"

var platform = runtime.GOOS + "/" + runtime.GOARCH

// fakes holds one compiled stand-in per behaviour and version.
var fakes struct {
	sync.Mutex
	dir   string
	built map[string]*sync.Once
}

type rig struct {
	t    *testing.T
	opt  Options
	key  ed25519.PrivateKey
	l    *Launcher
	stop func()
}

func parse(t *testing.T, v string) release.Version {
	t.Helper()
	p, err := release.ParseVersion(v)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func newRig(t *testing.T, image, behaviour string) *rig {
	t.Parallel()
	dir, err := os.MkdirTemp("/tmp", "f12l") // short: socket paths are limited to about 100 bytes
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	pub, key, _ := ed25519.GenerateKey(nil)
	r := &rig{t: t, key: key, opt: Options{BinDir: filepath.Join(dir, "bin"), RunDir: dir, Keys: []ed25519.PublicKey{pub},
		Env: []string{"RUN=" + dir}, ReadyWithin: time.Second, MigrateWithin: 5 * time.Second, Probation: 600 * time.Millisecond,
		MaxStarts: 3, StopWithin: 2 * time.Second, FirstRetry: 10 * time.Millisecond}}
	r.setImage(image, behaviour)
	if err := os.MkdirAll(r.opt.BinDir, 0o700); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *rig) setImage(version, behaviour string) {
	r.opt.Image = fake(r.t, version, behaviour)
	r.opt.Install = release.Installation{Image: parse(r.t, version), Engine: testEngine, Platform: platform}
}

// install puts a signed version into the bin directory, as f12 does after a download.
func (r *rig) install(version, behaviour string, change ...func(*release.Manifest)) {
	r.t.Helper()
	body, err := os.ReadFile(fake(r.t, version, behaviour))
	if err != nil {
		r.t.Fatal(err)
	}
	path := filepath.Join(r.opt.BinDir, FileName(version))
	sum, _ := hashFile(fake(r.t, version, behaviour))
	m := release.Manifest{Product: "f12", Version: version, Engine: testEngine, Artifacts: map[string]release.Artifact{platform: {SHA256: sum}}}
	for _, c := range change {
		c(&m)
	}
	raw, _ := json.Marshal(m)
	for name, content := range map[string][]byte{path: body, path + "." + release.ManifestName: raw,
		path + "." + release.SignatureName: []byte(release.Sign(raw, r.key))} {
		if err := os.WriteFile(name, content, 0o700); err != nil {
			r.t.Fatal(err)
		}
	}
}

// boot starts a launcher like a container start; calling it again is a container restart.
func (r *rig) boot() {
	r.t.Helper()
	l, err := New(r.opt)
	if err != nil {
		r.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { l.Run(ctx); close(done) }()
	var once sync.Once
	r.l, r.stop = l, func() { once.Do(func() { cancel(); <-done }) }
	r.t.Cleanup(r.stop)
}

func (r *rig) until(what string, ok func(Status) bool) {
	r.t.Helper()
	for end := time.Now().Add(12 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok(r.l.Status()) {
			return
		}
	}
	r.t.Fatalf("timed out waiting for %s; status %s", what, describe(r.l.Status()))
}

func (r *rig) settled(version string) {
	r.t.Helper()
	r.until(version+" to pass its trial", func(s Status) bool { return s.Running == version && !s.OnTrial })
}

func describe(s Status) string { return fmt.Sprintf("%+v alert %+v", s, s.Alert) }
