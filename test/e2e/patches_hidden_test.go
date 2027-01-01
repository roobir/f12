package e2e

// Virtual patches against bodies that do not say what they are, inside a real Envoy.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestVirtualPatchesReadDisguisedBodies(t *testing.T) {
	r, _ := protected(t, hello, model.SiteWAF{Mode: model.WAFLearn})
	r.put("settings", "settings", model.Settings{PublicHTTPSPort: 443, Patches: &model.Patches{New: model.PatchBlock}})
	client := r.client()
	send := func(path, kind, body string) int {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, r.url("x.test", path), strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if kind != "" {
			req.Header.Set("Content-Type", kind)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	const where, attack, form = "/api/session/reset_password", `{"token":{"select":1},"password":"x"}`, "application/x-www-form-urlencoded"
	for _, mode := range []string{model.WAFLearn, model.WAFPatches} {
		s := site("s", "x.test", "p")
		s.WAF = model.SiteWAF{Mode: mode}
		r.put("sites", "s", s)
		r.commit()
		for _, c := range [][2]string{{"application/json", attack}, {"", attack}, {"text/plain", attack}, {form, attack}, {"application/x-thing", attack}, {"image/png", attack},
			{"text/xml", attack}, {"application/json", "\xef\xbb\xbf" + attack}, {"", "\xef\xbb\xbf" + attack}, {"application/json", "/* a */" + attack}, {"text/plain", "// a\n" + attack}} {
			if status := send(where, c[0], c[1]); status != 403 {
				t.Errorf("%s: %q as %q: %d", mode, c[1], c[0], status)
			}
		}
		for _, c := range [][3]string{{where, "application/json", `{"token":"abc","password":"x"}`}, {where, form, "token=abc"}, {"/notes", "text/plain", attack},
			{"/notes", "", attack}, {"/notes", "application/json", "{"}, {"/notes", "image/png", "\x89PNG"}} {
			if status := send(c[0], c[1], c[2]); status != 200 {
				t.Errorf("%s: harmless %q as %q: %d", mode, c[2], c[1], status)
			}
		}
	}
}
