package api

import (
	"net/http"
	"strings"
	"testing"
)

const provider = `[{"kind":"identity","id":"idp","version":0,"body":{"id":"idp","name":"Radish","issuer":"https://id.test","clientId":"f12","authorizationUrl":"https://id.test/a","tokenUrl":"https://id.test/t","keysUrl":"https://id.test/k","scopes":["groups"],"groupsClaim":"groups"}}]`

func TestClientSecretsNeverComeBack(t *testing.T) {
	r := newRig(t)
	r.setUp()
	secret := `{"provider":"idp","tokenUrl":"https://id.test/t","secret":"cl13nt"}`
	r.expect(http.StatusConflict, "PUT", "/api/v1/identity/secrets", secret)
	r.expect(http.StatusOK, "PUT", "/api/v1/draft", provider)
	r.expect(http.StatusConflict, "PUT", "/api/v1/identity/secrets", strings.Replace(secret, "id.test", "attacker.test", 1))
	r.expect(http.StatusUnprocessableEntity, "PUT", "/api/v1/identity/secrets", strings.Replace(secret, "cl13nt", "", 1))
	if status, out, _ := r.call(r.client, "PUT", "/api/v1/identity/secrets", secret); status >= 500 {
		t.Fatalf("%d %s", status, out) // no Envoy confirms it here
	}
	list := r.expect(http.StatusOK, "GET", "/api/v1/identity/secrets", "")
	if !strings.Contains(list, `"tokenUrl":"https://id.test/t"`) {
		t.Errorf("stored secrets: %s", list)
	}
	for _, path := range []string{"identity/secrets", "draft", "audit"} {
		if out := r.expect(http.StatusOK, "GET", "/api/v1/"+path, ""); strings.Contains(out, "cl13nt") {
			t.Errorf("%s shows the secret", path)
		}
	}
}

func TestLookupExplainsWhatIsWrong(t *testing.T) {
	r := newRig(t)
	r.setUp()
	if out := r.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/identity/lookup", `{"issuer":"http://id.test"}`); !strings.Contains(out, "https://") {
		t.Error(out)
	}
}
