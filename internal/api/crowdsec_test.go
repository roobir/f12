package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestCrowdSecKeyStaysWithItsAddress(t *testing.T) {
	r := newRig(t)
	r.setUp()
	key := `{"url":"http://crowdsec.test:8080","key":"b0uncer"}`
	r.expect(http.StatusConflict, "PUT", "/api/v1/crowdsec/key", key)
	on := `[{"kind":"settings","id":"settings","version":0,"body":{"trustedProxies":[],"publicHttpsPort":443,"crowdSec":{"mode":"block","url":"http://crowdsec.test:8080","neverBlock":[]}}}]`
	r.expect(http.StatusOK, "PUT", "/api/v1/draft", on)
	if out := r.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/publish", `{"comment":"x"}`); !strings.Contains(out, "key for CrowdSec") {
		t.Errorf("published without a key: %s", out)
	}
	r.expect(http.StatusConflict, "PUT", "/api/v1/crowdsec/key", strings.Replace(key, "crowdsec.test", "attacker.test", 1))
	r.expect(http.StatusUnprocessableEntity, "PUT", "/api/v1/crowdsec/key", strings.Replace(key, "b0uncer", "", 1))
	r.expect(http.StatusNoContent, "PUT", "/api/v1/crowdsec/key", key)
	if out := r.expect(http.StatusOK, "GET", "/api/v1/crowdsec", ""); !strings.Contains(out, `"keyStored":true`) || strings.Contains(out, "b0uncer") {
		t.Error(out)
	}
	// Someone who does not know the key cannot have it sent elsewhere.
	if out := r.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/crowdsec/check", `{"url":"http://attacker.test"}`); !strings.Contains(out, "enter the key") {
		t.Error(out)
	}
}
