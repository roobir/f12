package rules

// Rules from a release list.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// serve publishes packs by version, beside releases of F12 itself.
func serve(t *testing.T, packs map[string][]byte) (list string) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if version, ok := strings.CutPrefix(r.URL.Path, "/pack/"); ok {
			w.Write(packs[version])
			return
		}
		entries := []map[string]any{{"tag_name": "v9.9.9"}, {"tag_name": Tag + "99.0.0", "draft": true}}
		for version := range packs {
			entries = append(entries, map[string]any{"tag_name": Tag + version, "assets": []map[string]string{
				{"name": FileName(version), "browser_download_url": "http://" + r.Host + "/pack/" + version}}})
		}
		json.NewEncoder(w).Encode(entries)
	}))
	t.Cleanup(s.Close)
	return s.URL + "/list"
}
