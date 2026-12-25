package api

// Who may change the firewall rules, and what the answers look like.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/rules"
)

func rulesIn(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := errors.Join(os.Mkdir(filepath.Join(dir, "rules"), 0o700), os.WriteFile(filepath.Join(dir, "VERSION"), []byte("4.25.3"), 0o600),
		os.WriteFile(filepath.Join(dir, "rules", "A.conf"), []byte("SecAction \"id:1\""), 0o600)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRulesAreForAdministrators(t *testing.T) {
	r := newRig(t)
	r.setUp()
	code, body, _ := r.call(r.client, "GET", "/api/v1/rules", "")
	var got rules.Status
	if err := json.Unmarshal([]byte(body), &got); code != 200 || err != nil || got.Active.Version != "4.25.3" || got.Active.Source != "image" || got.Staged != nil {
		t.Errorf("%d %s %v", code, body, err)
	}
	file := `{"data":"` + base64.StdEncoding.EncodeToString([]byte("not a pack")) + `"}`
	if code, body, _ := r.call(r.client, "POST", "/api/v1/rules/file", file); code != 409 || !strings.Contains(body, "not a complete rule pack") {
		t.Errorf("a wrong file: %d %s", code, body)
	}
	r.expect(409, "DELETE", "/api/v1/rules/trial", "")
	r.expect(409, "POST", "/api/v1/rules/pack/4.25.3/use", `{"gone":[]}`)
	r.expect(404, "POST", "/api/v1/rules/pack/9.9.9/use", `{"gone":[]}`)
	h := r.handover("/api/v1/users", `{"name":"olga","role":"operator"}`)
	if err := r.store.SetPassword(t.Context(), r.userID("olga"), auth.Hash(h.Password), 0); err != nil {
		t.Fatal(err)
	}
	operator := r.signInAs("olga", h.Password, 200)
	for request, body := range map[string]string{"POST rules/file": file, "POST rules/offer/4.26.0": "", "POST rules/pack/4.25.3/use": `{"gone":[]}`, "POST rules/pack/4.25.3/trial": "",
		"PUT rules/trial/accepted": `{"gone":[]}`, "DELETE rules/trial": ""} {
		method, path, _ := strings.Cut(request, " ")
		if code, _, _ := r.call(operator, method, "/api/v1/"+path, body); code != 403 {
			t.Errorf("an operator may %s: %d", request, code)
		}
	}
}
