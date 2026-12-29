package rules

// Newer virtual patches from outside.

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/roobir/f12/internal/feed"
	"github.com/roobir/f12/internal/patch"
)

func (r *rig) patches(version string, o patch.Offer) []byte {
	r.Helper()
	c := *patch.BuiltIn()
	c.Version = version
	extra := c.Patches[0]
	extra.ID, extra.Number = "CVE-2030-0001", 9000
	c.Patches = append(append([]patch.Patch{}, c.Patches...), extra)
	if o.Expires.IsZero() {
		o.Expires = time.Now().Add(time.Hour)
	}
	raw, err := patch.Sign(&c, o, r.key)
	r.must(err)
	return raw
}

func TestNewerPatchesReachTheProxies(t *testing.T) {
	r := newRig(t)
	version, err := r.AddPatches(t.Context(), r.patches("9.0.0", patch.Offer{}))
	r.must(err)
	if version != "9.0.0" || r.Patches().Version != version || r.proxies.running.Patches.Find("CVE-2030-0001") == nil {
		t.Errorf("%s: F12 has %s", version, r.Patches().Version)
	}
	r.restart("4.25.3")
	if r.Patches().Version != "9.0.0" || r.proxies.running.Patches.Version != "9.0.0" {
		t.Errorf("after a restart: %s", r.Patches().Version)
	}
	_, err = r.Add(t.Context(), r.signed("4.26.0")) // other rules keep the patches
	r.must(err)
	if r.proxies.running.Patches.Version != "9.0.0" {
		t.Errorf("after new rules: %s", r.proxies.running.Patches.Version)
	}
}

func TestPatchesThatAreRefused(t *testing.T) {
	r := newRig(t)
	add := func(raw []byte) error { _, err := r.AddPatches(t.Context(), raw); return err }
	r.refused("not a list", add([]byte("hello")))
	r.refused("the list that is in use", add(r.patches(patch.BuiltIn().Version, patch.Offer{})))
	r.refused("an old list", add(r.patches("9.0.0", patch.Offer{Expires: time.Now().Add(-time.Minute)})))
	r.refused("a list for a later F12", add(r.patches("9.0.0", patch.Offer{MinF12: "9.0.0"})))
	changed := r.patches("9.0.0", patch.Offer{})
	changed[len(changed)-3]++
	r.refused("a changed list", add(changed))
	mine := r.key
	_, r.key, _ = ed25519.GenerateKey(nil)
	r.refused("a stranger's list", add(r.patches("9.0.0", patch.Offer{})))
	r.key = mine
	r.proxies.refuse = errors.New("a host refuses")
	if err := add(r.patches("9.0.0", patch.Offer{})); !errors.Is(err, r.proxies.refuse) || r.Patches().Version != patch.BuiltIn().Version {
		t.Errorf("refused by a host: %v, and F12 has %s", err, r.Patches().Version)
	}
}

func TestPatchesFromTheReleaseList(t *testing.T) {
	r := newRig(t)
	raw := r.patches("9.0.0", patch.Offer{Changelog: "one more"})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path == "/file" {
			w.Write(raw)
			return
		}
		json.NewEncoder(w).Encode([]map[string]any{{"tag_name": "v9.9.9"}, {"tag_name": Tag + "99.0.0"},
			{"tag_name": PatchTag + "9.0.0", "assets": []map[string]string{{"name": PatchFile("9.0.0"), "browser_download_url": "http://" + q.Host + "/file"}}}})
	}))
	defer server.Close()
	r.Feed = feed.New(server.URL)
	offer, err := r.CheckPatches(t.Context())
	r.must(err)
	if offer.Version != "9.0.0" || offer.Added != 1 || offer.Changelog != "one more" {
		t.Errorf("%+v", offer)
	}
	r.refused("a list that is not on offer", r.FetchPatches(t.Context(), "8.0.0"))
	r.must(r.FetchPatches(t.Context(), "9.0.0"))
	if offer, err = r.CheckPatches(t.Context()); err != nil || offer.Version != "" {
		t.Errorf("offered again: %+v %v", offer, err)
	}
}
