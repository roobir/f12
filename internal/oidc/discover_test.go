package oidc

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func serve(t *testing.T, answer func(self string) string) (address, ca string) {
	t.Helper()
	var s *httptest.Server
	s = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/realm"+wellKnown {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(answer(s.URL + "/realm")))
	}))
	t.Cleanup(s.Close)
	return s.URL + "/realm", string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw}))
}

func document(issuer, more string) string {
	return `{"issuer":"` + issuer + `","authorization_endpoint":"https://id.test/a","token_endpoint":"https://id.test/t","jwks_uri":"https://id.test/k"` + more + `}`
}

func TestDiscover(t *testing.T) {
	address, ca := serve(t, func(self string) string {
		return document(self, `,"scopes_supported":["openid","groups","email","other"],"token_endpoint_auth_methods_supported":["client_secret_post"]`)
	})
	for _, typed := range []string{address, address + "/", " " + address + wellKnown} {
		f, err := Discover(t.Context(), typed, ca)
		if err != nil {
			t.Fatal(err)
		}
		if f.Issuer != address || f.TokenURL != "https://id.test/t" || f.KeysURL != "https://id.test/k" || f.BasicAuth || !slices.Equal(f.Scopes, []string{"email", "groups"}) {
			t.Errorf("%q: %+v", typed, f)
		}
	}
}

func TestDiscoverDefaults(t *testing.T) {
	address, ca := serve(t, func(self string) string { return document(self, "") })
	f, err := Discover(t.Context(), address, ca)
	if err != nil || !f.BasicAuth || !slices.Equal(f.Scopes, []string{"profile", "email"}) {
		t.Errorf("%+v %v", f, err)
	}
}

func TestDiscoverRefuses(t *testing.T) {
	good, ca := serve(t, func(self string) string { return document(self, "") })
	other, otherCA := serve(t, func(string) string { return document("https://other.test", "") })
	plain, plainCA := serve(t, func(self string) string {
		return strings.Replace(document(self, ""), "https://id.test/t", "http://id.test/t", 1)
	})
	exit, exitCA := serve(t, func(self string) string { return document(self, `,"end_session_endpoint":"http://id.test/o"`) })
	page, pageCA := serve(t, func(string) string { return "<html>" })
	for _, c := range []struct{ address, ca, want string }{
		{"http://id.test", "", "https://"}, {good, "", "did not answer"}, {good, "nonsense", "no PEM"}, {good + "/elsewhere", ca, "404"},
		{plain, plainCA, "without https://"}, {exit, exitCA, "without https://"},
		{other, otherCA, "https://other.test"}, {page, pageCA, "no OpenID Connect"},
	} {
		if _, err := Discover(t.Context(), c.address, c.ca); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.address, err, c.want)
		}
	}
}
