package api

// Who may see and change virtual patches, and the systems below F12.

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/auth"
)

// operator signs in somebody who is no administrator.
func (r *rig) operator() (call func(method, path, body string) (int, string)) {
	r.t.Helper()
	h := r.handover("/api/v1/users", `{"name":"olga","role":"operator"}`)
	if err := r.store.SetPassword(r.t.Context(), r.userID("olga"), auth.Hash(h.Password), 0); err != nil {
		r.t.Fatal(err)
	}
	client := r.signInAs("olga", h.Password, 200)
	return func(method, path, body string) (int, string) {
		code, out, _ := r.call(client, method, "/api/v1/"+path, body)
		return code, out
	}
}

func TestPatchesInTheAPI(t *testing.T) {
	r := newRig(t)
	r.setUp()
	if out := r.expect(200, "GET", "/api/v1/patches", ""); !strings.Contains(out, `"id":"CVE-2026-`) || strings.Contains(out, "SecRule") {
		t.Errorf("the list: %.300s", out)
	}
	if out := r.expect(200, "GET", "/api/v1/patches/counts", ""); strings.TrimSpace(out) != "{}" {
		t.Errorf("counts without events: %s", out)
	}
	file := `{"data":"` + base64.StdEncoding.EncodeToString([]byte("not a list")) + `"}`
	if out := r.expect(409, "POST", "/api/v1/patches/file", file); !strings.Contains(out, "not a file with virtual patches") {
		t.Errorf("a wrong file: %s", out)
	}
	operator := r.operator()
	for _, path := range []string{"patches/file", "patches/offer/9.0.0"} {
		if code, _ := operator("POST", path, file); code != 403 {
			t.Errorf("an operator may POST %s: %d", path, code)
		}
	}
}

func TestSystemsInTheAPI(t *testing.T) {
	r := newRig(t)
	r.setUp()
	r.api.Base.Socket = "/none"
	if out := r.expect(200, "GET", "/api/v1/base", ""); !strings.Contains(out, `"id":"local"`) || strings.Contains(out, "status") {
		t.Errorf("without a helper: %s", out)
	}
	r.expect(409, "POST", "/api/v1/base/local/update", "")
	r.expect(400, "POST", "/api/v1/base/local/nightly", "")
	r.expect(409, "POST", "/api/v1/base/unknown/update", "")
	operator := r.operator()
	if code, _ := operator("GET", "base", ""); code != 200 {
		t.Errorf("an operator does not see the systems: %d", code)
	}
	if code, _ := operator("POST", "base/local/update", ""); code != 403 {
		t.Errorf("an operator may update a system: %d", code)
	}
}
