package api

import (
	"strings"
	"testing"
)

func TestUpdatesCanBeOff(t *testing.T) {
	r := newRig(t)
	r.setUp()
	r.api.UpdatesOff = "start a new image"
	if out := r.expect(409, "POST", "/api/v1/update/0.1.1", ""); !strings.Contains(out, "start a new image") {
		t.Error(out)
	}
}

func TestTheDailyLookCanBeTurnedOff(t *testing.T) {
	r := newRig(t)
	r.setUp()
	for _, want := range []string{"true", "false", "true"} {
		if out := r.expect(200, "GET", "/api/v1/status", ""); !strings.Contains(out, `"looksForUpdates":`+want) {
			t.Errorf("%s: %s", want, out)
		}
		r.expect(204, "PUT", "/api/v1/update/look", `{"on":`+map[string]string{"true": "false", "false": "true"}[want]+`}`)
	}
}
