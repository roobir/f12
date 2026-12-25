package api

// Exporting asks who is there, and importing only makes a draft.

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

const objects = `[{"kind":"pools","id":"p","version":0,"body":{"id":"p","name":"web","algorithm":"round_robin","members":[{"address":"192.0.2.1","port":80,"weight":1,"group":0,"state":"enabled"}],"minActive":0,"persistence":{"kind":""},"upstreamTls":{"enabled":false,"verify":false},"limits":{"maxConnections":0,"maxPending":0,"maxRetries":0,"connectTimeoutSecs":0},"outlier":{"enabled":false,"errors":0,"ejectSecs":0,"maxEjectPercent":0},"http2":false}}]`

func TestBundleFromOneToAnother(t *testing.T) {
	from := newRig(t)
	from.setUp()
	from.expect(200, "PUT", "/api/v1/draft", objects)
	from.expect(403, "POST", "/api/v1/bundle/export", body("password", "wrong", "passphrase", "a long passphrase"))
	from.expect(400, "POST", "/api/v1/bundle/export", body("password", password, "passphrase", "short"))
	secret, _ := from.enable()
	from.expect(403, "POST", "/api/v1/bundle/export", body("password", password, "passphrase", "a long passphrase"))
	out := from.expect(200, "POST", "/api/v1/bundle/export", body("password", password, "passphrase", "a long passphrase", "code", app(t, secret, 1)))
	var file bundleFile
	if err := json.Unmarshal([]byte(out), &file); err != nil {
		t.Fatal(err)
	}
	data := base64.StdEncoding.EncodeToString(file.Data)

	to := newSecondRig(t)
	to.setUp()
	to.expect(400, "POST", "/api/v1/bundle/inspect", body("data", data, "passphrase", "another passphrase"))
	to.expect(400, "POST", "/api/v1/bundle/inspect", body("data", strings.Repeat("AAAA", 2<<20), "passphrase", "p")) // read, and not a bundle
	if out := to.expect(200, "POST", "/api/v1/bundle/inspect", body("data", data, "passphrase", "a long passphrase")); !strings.Contains(out, `"pools":["web"]`) {
		t.Errorf("content: %s", out)
	}
	to.expect(400, "POST", "/api/v1/bundle/import", body("data", data, "passphrase", "a long passphrase"))
	to.expect(200, "POST", "/api/v1/bundle/import", body("data", data, "passphrase", "a long passphrase", "mode", "replace"))
	if out := to.expect(200, "GET", "/api/v1/changes", ""); !strings.Contains(out, `"web"`) {
		t.Errorf("the import is not a draft: %s", out)
	}
	if log := from.expect(200, "GET", "/api/v1/audit", ""); !strings.Contains(log, "exported a bundle") || strings.Contains(log, "a long passphrase") {
		t.Errorf("audit log: %s", log)
	}
}
