package hosts

// Hosts take turns with a new version, and the first failure ends it.

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/release"
)

const oldVersion = "0.0.0-alpha" // lower than the one of a test

func (r *rig) twoHosts() (a, b *peer, ids []string) {
	r.Helper()
	r.service.BinDir = r.TempDir()
	path := filepath.Join(r.service.BinDir, launcher.FileName(release.Current))
	for _, suffix := range []string{"", "." + release.ManifestName, "." + release.SignatureName} {
		if err := os.WriteFile(path+suffix, []byte("file"+suffix), 0o600); err != nil {
			r.Fatal(err)
		}
	}
	_, a = r.join(r.invite("a", "default", time.Minute))
	_, b = r.join(r.invite("b", "default", time.Minute))
	a.says(nil)
	b.says(nil)
	return a, b, []string{r.view("a").ID, r.view("b").ID}
}

func (r *rig) view(name string) View {
	r.Helper()
	all, err := r.service.List(r.Context())
	if err != nil {
		r.Fatal(err)
	}
	for _, v := range all {
		if v.Name == name {
			return v
		}
	}
	r.Fatalf("no host %s", name)
	return View{}
}

// says sends a report and returns the version that the host should install.
func (p *peer) says(change func(*link.Report)) string {
	p.Helper()
	report := link.Report{Version: oldVersion, Engine: release.Engine, EngineUp: true, Started: 1, Updates: &link.Updates{Platform: runtime.GOOS + "/" + runtime.GOARCH}}
	if change != nil {
		change(&report)
	}
	var reply link.Reply
	if status := p.callInto(http.MethodPost, link.ReportPath, report, &reply); status != http.StatusOK {
		p.Fatal(status)
	}
	return reply.Update
}

func TestHostsTakeTurns(t *testing.T) {
	r := newRig(t)
	a, b, ids := r.twoHosts()
	if v := r.view("a"); v.Update != UpdateReady {
		t.Fatalf("%+v", v)
	}
	if err := r.service.UpdateHosts(ids); err != nil {
		t.Fatal(err)
	}
	if first, second := a.says(nil), b.says(nil); first != release.Current || second != "" || r.view("b").Update != UpdateWaiting {
		t.Errorf("a gets %q, b %q", first, second)
	}
	if status, body := a.call(http.MethodGet, link.UpdatePath+release.Current+"/"+release.ManifestName, nil); status != 200 || string(body) != "file."+release.ManifestName {
		t.Errorf("%d %s", status, body)
	}
	for _, wrong := range []string{release.Current + "/state.json", "9.9.9/f12", release.Current + "/..%2fstate.json"} {
		if status, _ := a.call(http.MethodGet, link.UpdatePath+wrong, nil); status != 404 {
			t.Errorf("%s: %d", wrong, status)
		}
	}
	updated := func(r *link.Report) { r.Version, r.Started = release.Current, 2 }
	a.says(updated)
	if got := b.says(nil); got != "" {
		t.Error("the next one starts before the first one has proven itself")
	}
	r.service.mu.Lock()
	r.service.rollout.good = time.Now().Add(-2 * proven)
	r.service.mu.Unlock()
	a.says(updated)
	if got := b.says(nil); got != release.Current || r.view("a").Update != "" {
		t.Errorf("b gets %q", got)
	}
}

func TestARemovedHostDoesNotHoldUpTheOthers(t *testing.T) {
	r := newRig(t)
	a, b, ids := r.twoHosts()
	if err := r.service.UpdateHosts(ids); err != nil {
		t.Fatal(err)
	}
	if a.says(nil) != release.Current || b.says(nil) != "" {
		t.Fatal("the first host does not have the first turn")
	}
	if _, err := r.service.Remove(t.Context(), ids[0]); err != nil {
		t.Fatal(err)
	}
	if b.says(nil) != release.Current {
		t.Error("the second host still waits for a host that was removed")
	}
}

func TestAFailureEndsTheUpdate(t *testing.T) {
	for want, change := range map[string]func(*link.Report){
		"no space":             func(r *link.Report) { r.Updates.Tried, r.Updates.Problem = release.Current, "no space" },
		"it did not get ready": func(r *link.Report) { r.Started, r.Updates.Undone = 2, "it did not get ready" },
	} {
		t.Run(want, func(t *testing.T) {
			r := newRig(t)
			a, b, ids := r.twoHosts()
			if err := r.service.UpdateHosts(ids); err != nil {
				t.Fatal(err)
			}
			a.says(nil)
			if again := a.says(change); again != "" {
				t.Error("it is asked again and again")
			}
			if v := r.view("a"); v.Update != UpdateFailed || !strings.Contains(v.UpdateProblem, want) || b.says(nil) != "" || r.view("b").Update != UpdateReady {
				t.Errorf("%+v", v)
			}
			if last, err := r.store.LastNews(t.Context(), HostUpdateFailed); err != nil || !strings.Contains(last.Message, want) {
				t.Errorf("%+v %v", last, err)
			}
			if err := r.service.UpdateHosts(ids[:1]); err != nil || a.says(nil) != release.Current {
				t.Errorf("a second try: %v", err)
			}
		})
	}
}

func TestWhoNeedsAnImage(t *testing.T) {
	r := newRig(t)
	a, _, ids := r.twoHosts()
	for name, change := range map[string]func(*link.Report){
		"another engine":    func(r *link.Report) { r.Engine = "other" },
		"another processor": func(r *link.Report) { r.Updates.Platform = "plan9/amd64" },
		"an older version":  func(r *link.Report) { r.Updates = nil },
	} {
		a.says(change)
		if v := r.view("a"); v.Update != UpdateImage {
			t.Errorf("%s: %q", name, v.Update)
		}
		if err := r.service.UpdateHosts(ids[:1]); err == nil {
			t.Errorf("%s: it was accepted", name)
		}
	}
	a.says(nil)
	r.service.BinDir = r.TempDir() // this version came with the image
	if v := r.view("a"); v.Update != UpdateImage {
		t.Error(v.Update)
	}
}
