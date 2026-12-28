package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/launcher"
	"github.com/roobir/f12/internal/release"
)

// source is an update server whose releases a test can tamper with.
type source struct {
	t       *testing.T
	key     ed25519.PrivateKey
	server  *httptest.Server
	files   map[string][]byte
	entries []map[string]any
	notes   map[string]string
}

func newSource(t *testing.T) (*source, ed25519.PublicKey) {
	pub, key, _ := ed25519.GenerateKey(nil)
	s := &source{t: t, key: key, files: map[string][]byte{}}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/list" {
			json.NewEncoder(w).Encode(s.entries)
			return
		}
		body, ok := s.files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(body)
	}))
	t.Cleanup(s.server.Close)
	return s, pub
}

func (s *source) add(version, engine string) {
	binary := []byte("binary " + version)
	sum := sha256.Sum256(binary)
	raw, _ := json.Marshal(release.Manifest{Product: release.Product, Version: version, Engine: engine, Expires: time.Now().Add(time.Hour), Changelog: s.notes[version],
		Artifacts: map[string]release.Artifact{"linux/amd64": {File: "f12-linux-amd64", SHA256: hex.EncodeToString(sum[:]), Size: int64(len(binary))}}})
	assets := []map[string]string{}
	for name, body := range map[string][]byte{"f12-linux-amd64": binary, release.ManifestName: raw, release.SignatureName: []byte(release.Sign(raw, s.key))} {
		path := "/" + version + "/" + name
		s.files[path] = body
		assets = append(assets, map[string]string{"name": name, "browser_download_url": s.server.URL + path})
	}
	s.entries = append(s.entries, map[string]any{"tag_name": "v" + version, "assets": assets})
}

func (s *source) updater(pub ed25519.PublicKey, running string) *Updater {
	v, err := release.ParseVersion(running)
	if err != nil {
		s.t.Fatal(err)
	}
	return New(feed.New(s.server.URL+"/list"), s.t.TempDir(), []ed25519.PublicKey{pub},
		release.Installation{Image: v, Running: v, Engine: "e1", Platform: "linux/amd64"}, nil)
}

func TestOffers(t *testing.T) {
	for _, c := range []struct {
		name, running  string
		add            [][2]string
		install, image string
	}{
		{"nothing newer", "1.4.0", [][2]string{{"1.3.9", "e1"}, {"1.4.0", "e1"}}, "", ""},
		{"newest compatible", "1.4.0", [][2]string{{"1.4.1", "e1"}, {"1.10.0", "e1"}, {"1.9.0", "e1"}}, "1.10.0", ""},
		{"major needs an image, minor does not", "1.4.0", [][2]string{{"2.0.0", "e1"}, {"1.4.1", "e1"}}, "1.4.1", "2.0.0"},
		{"other engine needs an image", "1.4.0", [][2]string{{"1.5.0", "e2"}, {"1.4.1", "e1"}}, "1.4.1", "1.5.0"},
		{"previews are not offered", "1.4.0", [][2]string{{"1.5.0-rc.1", "e1"}}, "", ""},
		{"before 1.0 only patches", "0.1.0", [][2]string{{"0.2.0", "e1"}, {"0.1.1", "e1"}}, "0.1.1", "0.2.0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, pub := newSource(t)
			for _, a := range c.add {
				s.add(a[0], a[1])
			}
			o, err := s.updater(pub, c.running).Check(t.Context(), false)
			if err != nil || o.Install != c.install || o.Image != c.image {
				t.Errorf("offer %+v %v", o, err)
			}
		})
	}
}

func TestSecurityIsSaid(t *testing.T) {
	for want, versions := range map[string][][2]string{
		"true false":  {{"1.4.1", "e1"}, {"1.4.2", "e1"}}, // the older one is about security, the newest is not
		"true true":   {{"1.4.1", "e2"}, {"1.4.2", "e1"}},
		"false false": {{"1.4.2", "e1"}},
	} {
		s, pub := newSource(t)
		s.notes = map[string]string{"1.4.1": "### Security\n- A hole"}
		for _, v := range versions {
			s.add(v[0], v[1])
		}
		o, err := s.updater(pub, "1.4.0").Check(t.Context(), false)
		if err != nil || fmt.Sprint(o.Security, " ", o.ImageSecurity) != want || o.Install != "1.4.2" {
			t.Errorf("%s: %+v %v", want, o, err)
		}
	}
}

func TestHostileServer(t *testing.T) {
	for name, tamper := range map[string]func(*source){
		"changed manifest":  func(s *source) { s.files["/1.4.1/manifest.json"] = append(s.files["/1.4.1/manifest.json"], '\n') },
		"signature missing": func(s *source) { delete(s.files, "/1.4.1/manifest.sig") },
		"other binary":      func(s *source) { s.files["/1.4.1/f12-linux-amd64"] = []byte("binary 6.6.6") },
		"endless binary": func(s *source) {
			s.files["/1.4.1/f12-linux-amd64"] = []byte("binary 1.4.1" + strings.Repeat("x", 1<<20))
		},
		"cut-off binary":          func(s *source) { s.files["/1.4.1/f12-linux-amd64"] = []byte("bin") },
		"old release as new name": func(s *source) { s.add("1.3.0", "e1"); s.entries[1]["tag_name"] = "v1.4.2" },
	} {
		t.Run(name, func(t *testing.T) {
			s, pub := newSource(t)
			s.add("1.4.1", "e1")
			tamper(s)
			u := s.updater(pub, "1.4.0")
			o, err := u.Check(t.Context(), false)
			if err == nil {
				err = u.download(t.Context(), o.candidate)
			}
			if err == nil {
				t.Error("it was accepted")
			}
			if _, err := os.Stat(filepath.Join(u.binDir, launcher.FileName("1.4.1"))); !os.IsNotExist(err) {
				t.Error("the bad binary was kept")
			}
		})
	}
}

func TestDownloadStoresAllThreeFiles(t *testing.T) {
	s, pub := newSource(t)
	s.add("1.4.1", "e1")
	u := s.updater(pub, "1.4.0")
	o, err := u.Check(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := u.download(t.Context(), o.candidate); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(u.binDir, "*"))
	if len(files) != 3 {
		t.Errorf("files %v", files)
	}
}

func TestAskingAgainFindsWhatIsNew(t *testing.T) {
	s, pub := newSource(t)
	s.add("1.4.0", "e1")
	u := s.updater(pub, "1.4.0")
	check := func(again bool, want string) {
		t.Helper()
		o, err := u.Check(t.Context(), again)
		if err != nil || o.Install != want || o.CheckedAt == 0 {
			t.Errorf("offer %+v %v, want %q", o, err, want)
		}
	}
	check(true, "")
	s.add("1.4.1", "e1")
	check(true, "") // twice within a minute
	u.checked = time.Now().Add(-2 * time.Minute)
	u.feed = feed.New(s.server.URL + "/list") // its own memory is tested there
	check(false, "")
	check(true, "1.4.1")
}

func TestTakingAVersionFromAnotherHost(t *testing.T) {
	s, pub := newSource(t)
	s.add("1.4.1", "e1")
	there := s.updater(pub, "1.4.0")
	o, err := there.Check(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := there.download(t.Context(), o.candidate); err != nil {
		t.Fatal(err)
	}
	take := func(change func(name string, body []byte) []byte) error {
		return Take(t.Context(), t.TempDir(), there.keys, there.install, "1.4.1", func(_ context.Context, name string) (io.ReadCloser, error) {
			f, err := Open(there.binDir, "1.4.1", name)
			if err != nil {
				return nil, err
			}
			defer f.Close()
			body, err := io.ReadAll(f)
			return io.NopCloser(bytes.NewReader(change(name, body))), err
		})
	}
	if err := take(func(_ string, body []byte) []byte { return body }); err != nil {
		t.Error(err)
	}
	for _, tampered := range []string{Binary, release.ManifestName, release.SignatureName} {
		if err := take(func(name string, body []byte) []byte {
			if name == tampered {
				return append([]byte("x"), body...)
			}
			return body
		}); err == nil {
			t.Errorf("another %s was accepted", tampered)
		}
	}
	if _, err := Open(there.binDir, "../1", Binary); err == nil {
		t.Error("a path as a version")
	}
}

func TestALookOrDownloadDoesNotHoldUpTheStatus(t *testing.T) {
	arrived, goOn := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { close(arrived); <-goOn }))
	defer slow.Close()
	defer close(goOn)
	v, _ := release.ParseVersion("0.1.0")
	u := New(feed.New(slow.URL), t.TempDir(), nil, release.Installation{Image: v, Running: v}, nil)
	go u.Check(t.Context(), true)
	<-arrived
	done := make(chan *Offer)
	go func() { done <- u.Latest() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("the status waits for the update server")
	}
}
