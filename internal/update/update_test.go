package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	raw, _ := json.Marshal(release.Manifest{Product: release.Product, Version: version, Engine: engine, Expires: time.Now().Add(time.Hour), Changelog: "notes " + version,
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
			o, err := s.updater(pub, c.running).Check(t.Context())
			if err != nil || o.Install != c.install || o.Image != c.image {
				t.Errorf("offer %+v %v", o, err)
			}
		})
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
			o, err := u.Check(t.Context())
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
	o, err := u.Check(t.Context())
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
