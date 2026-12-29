package e2e

// Virtual patches inside a real Envoy: they decide on their own, whatever the site does with other attacks.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
)

func TestVirtualPatches(t *testing.T) {
	r, events := protected(t, hello, model.SiteWAF{Mode: model.WAFLearn})
	client := r.client()
	send := func(method, path, kind, body string) int {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, r.url("x.test", path), strings.NewReader(body))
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
	// One is seen in the address, the other only in the body.
	address := func() int { return send("GET", "/index.php?%ADd+allow_url_include%3d1", "", "") }
	body := func() int {
		return send("POST", "/api/session/reset_password", "application/json", `{"token":{"select":1},"password":"x"}`)
	}
	use := func(p *model.Patches) {
		t.Helper()
		r.put("settings", "settings", model.Settings{PublicHTTPSPort: 443, Patches: p})
		r.commit()
	}
	if a, b := address(), body(); a != 200 || b != 200 {
		t.Errorf("without a decision, patches only watch: %d %d", a, b)
	}
	r.eventually("two reports", func() bool { return len(events()) == 2 })
	for _, e := range events() {
		if e.Blocked || len(e.Rules) == 0 || !strings.Contains(e.Rules[0].Message, "CVE-") {
			t.Errorf("the report is %+v", e)
		}
	}
	use(&model.Patches{New: model.PatchBlock})
	if a, b := address(), body(); a != 403 || b != 403 {
		t.Errorf("on a site that is learning: %d %d", a, b)
	}
	if status := send("GET", "/?q="+url.QueryEscape(script), "", ""); status != 200 {
		t.Errorf("other attacks on a site that is learning: %d", status)
	}
	use(&model.Patches{New: model.PatchBlock, Modes: map[string]string{"CVE-2024-4577": model.PatchOff}})
	if a, b := address(), body(); a != 200 || b != 403 {
		t.Errorf("with one patch off: %d %d", a, b)
	}
	s := site("s", "x.test", "p")
	s.WAF = model.SiteWAF{Mode: model.WAFLearn, Patches: model.PatchWatch}
	r.put("sites", "s", s)
	r.commit()
	if a, b := address(), body(); a != 200 || b != 200 {
		t.Errorf("a site that only watches: %d %d", a, b)
	}
	s.WAF.Patches = model.PatchBlock
	r.put("sites", "s", s)
	r.put("settings", "settings", model.Settings{PublicHTTPSPort: 443, Patches: &model.Patches{Modes: map[string]string{"CVE-2024-4577": model.PatchOff}}})
	r.commit()
	if a, b := address(), body(); a != 200 || b != 403 {
		t.Errorf("a site that blocks on its own, with one patch off everywhere: %d %d", a, b)
	}
	s.WAF = model.SiteWAF{Mode: model.WAFPatches, Patches: model.PatchBlock}
	r.put("sites", "s", s)
	r.commit()
	if a, status := body(), send("GET", "/?q="+url.QueryEscape(script), "", ""); a != 403 || status != 200 {
		t.Errorf("a site with only patches: %d %d", a, status)
	}
}
