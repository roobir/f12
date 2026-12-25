package upgrade

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	password = "a long test password"
	driver   = "f12-upgrade-driver" // the name run.sh gives the container this test runs in
)

type rig struct {
	t                   *testing.T
	name, admin, public string
	backend             string // the address of host
	browser             *http.Client
	host                *httptest.Server // the site's backend and the update server

	mu       sync.Mutex
	releases []string
	banned   []string // by the stand-in for CrowdSec
}

func start(t *testing.T, extra ...string) *rig {
	t.Parallel()
	image := os.Getenv("F12_IMAGE")
	if image == "" {
		t.Skip("F12_IMAGE is not set")
	}
	r := newRig(t)
	args := append([]string{"run", "-d", "--name", r.name, "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--tmpfs", "/run/f12:mode=0700,uid=65532,gid=65532", "--network", os.Getenv("F12_NETWORK"), "-e", "F12_UPDATE_SOURCE=" + r.hostURL("/releases")}, extra...)
	r.docker(append(args, image)...)
	t.Cleanup(func() {
		if t.Failed() {
			t.Log(r.docker("logs", "--tail", "60", r.name))
		}
		r.docker("rm", "-f", "-v", r.name)
	})
	r.admin, r.public = r.name+":8181", r.name+":8443"
	return r
}

func (r *rig) hostURL(path string) string {
	return fmt.Sprintf("http://"+driver+":%d%s", r.host.Listener.Addr().(*net.TCPAddr).Port, path)
}

// newRig has a browser and a backend, but no F12 yet.
func newRig(t *testing.T) *rig {
	jar, _ := cookiejar.New(nil)
	r := &rig{t: t, name: strings.ToLower("f12-" + t.Name()), backend: driver, browser: &http.Client{Jar: jar, Timeout: 30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}}
	l, err := net.Listen("tcp", "0.0.0.0:0") // F12 reaches this over the shared Docker network
	if err != nil {
		t.Fatal(err)
	}
	r.host = &httptest.Server{Listener: l, Config: &http.Server{Handler: http.HandlerFunc(r.serve)}}
	r.host.Start()
	t.Cleanup(r.host.Close)
	return r
}

// docker runs a command. F12_RUN_ARGS adds arguments to every container, such as "--tmpfs /tmp" for
// Rosetta, which needs it to translate amd64 programs in a read-only container.
func (r *rig) docker(args ...string) string {
	r.t.Helper()
	if args[0] == "run" {
		args = slices.Insert(args, 1, strings.Fields(os.Getenv("F12_RUN_ARGS"))...)
	}
	out, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		r.t.Fatalf("docker %s: %v %s", args[0], err, out)
	}
	return strings.TrimSpace(string(out))
}

func dockerOutput(args ...string) (string, error) {
	out, err := exec.Command("docker", args...).CombinedOutput()
	return string(out), err
}

func dockerQuiet(args ...string) { _ = exec.Command("docker", args...).Run() }

func (r *rig) serve(w http.ResponseWriter, q *http.Request) {
	dir := os.Getenv("F12_RELEASES")
	if file, ok := strings.CutPrefix(q.URL.Path, "/files/"); ok {
		http.ServeFile(w, q, filepath.Join(dir, filepath.Clean("/"+file)))
		return
	}
	if q.URL.Path == "/v1/decisions/stream" {
		r.decisions(w, q)
		return
	}
	if q.URL.Path != "/releases" {
		fmt.Fprint(w, "backend")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	list := []map[string]any{}
	for _, v := range r.releases {
		assets := []map[string]string{}
		files, _ := os.ReadDir(filepath.Join(dir, v))
		for _, f := range files {
			assets = append(assets, map[string]string{"name": f.Name(), "browser_download_url": r.hostURL("/files/" + v + "/" + f.Name())})
		}
		tag := "v" + v
		if strings.HasPrefix(v, "rules-") {
			tag = v
		}
		list = append(list, map[string]any{"tag_name": tag, "assets": assets})
	}
	json.NewEncoder(w).Encode(list)
}

func (r *rig) publishRelease(v string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.releases = append(r.releases, v)
}

func (r *rig) eventually(what string, ok func() bool) {
	r.t.Helper()
	for end := time.Now().Add(45 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if ok() {
			return
		}
	}
	r.t.Fatalf("timed out waiting for %s", what)
}

var codeRE = regexp.MustCompile(`code=(\S+)`)
