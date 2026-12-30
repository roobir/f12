package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

func TestMetricsNeedTheirToken(t *testing.T) {
	r := newRig(t)
	r.setUp()
	r.expect(404, "GET", "/metrics", "")
	made := func() string {
		var out struct{ Token string }
		if err := json.Unmarshal([]byte(r.expect(200, "POST", "/api/v1/metrics-access", "")), &out); err != nil || len(out.Token) < 40 {
			t.Fatalf("%+v %v", out, err)
		}
		return out.Token
	}
	first, token := made(), made()
	r.expect(401, "GET", "/metrics", "") // a session is not enough
	stranger := r.browser()
	for _, header := range []string{"", "Bearer ", "Bearer x", "Bearer " + first, "Basic " + token} {
		if status, _, _ := r.call(stranger, "GET", "/metrics", "", "Authorization", header); status != 401 {
			t.Errorf("%q: %d", header, status)
		}
	}
	status, out, _ := r.call(stranger, "GET", "/metrics", "", "Authorization", "Bearer "+token)
	if status != 200 || !strings.Contains(out, "# TYPE f12_info gauge\nf12_info{version=") || !strings.Contains(out, `f12_disk_bytes{host="local"} `) {
		t.Errorf("%d %s", status, out)
	}
	if status, _, _ := r.call(stranger, "GET", "/api/v1/status", "", "Authorization", "Bearer "+token); status != 401 {
		t.Errorf("the token opens the interface: %d", status)
	}
	if out := r.expect(200, "GET", "/api/v1/metrics-access", ""); strings.Contains(out, token) || !strings.Contains(out, "true") {
		t.Error(out)
	}
	r.expect(204, "DELETE", "/api/v1/metrics-access", "")
	r.expect(404, "GET", "/metrics", "")
}

func TestOnlyAdministratorsOpenMetrics(t *testing.T) {
	r := newRig(t)
	r.setUp()
	u, err := r.store.UserByName(t.Context(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.store.CreateUser(t.Context(), store.User{ID: "other", Name: "other", Role: auth.RoleAdmin}); err != nil {
		t.Fatal(err)
	}
	if err := r.store.SetRole(t.Context(), u.ID, auth.RoleOperator); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"GET", "POST", "DELETE"} {
		r.expect(403, method, "/api/v1/metrics-access", "")
	}
	r.expect(200, "GET", "/api/v1/machines", "")
	r.expect(200, "GET", "/api/v1/history?range=week", "")
	r.expect(200, "GET", "/api/v1/history?range=day&site=x", "")
	r.expect(400, "GET", "/api/v1/history?range=year", "")
}

func TestLabelsAreEscaped(t *testing.T) {
	e := &exposition{}
	add := e.family("x", "gauge", "Help.")
	add(1.5, "a", "one \"two\"\\\nthree")
	add(2)
	if got, want := e.String(), "# HELP x Help.\n# TYPE x gauge\nx{a=\"one \\\"two\\\"\\\\\\nthree\"} 1.5\nx{} 2\n"; got != want {
		t.Errorf("%q instead of %q", got, want)
	}
}
