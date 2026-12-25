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
