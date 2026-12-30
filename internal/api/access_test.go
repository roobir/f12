package api

// Who may do what: sessions, roles, cross-site requests and throttling.

import (
	"testing"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

func TestEverythingNeedsASession(t *testing.T) {
	r := newRig(t)
	for _, path := range []string{"me", "draft", "changes", "snapshots", "certificates", "acme/providers", "acme/account", "status", "live", "audit", "update", "users", "rules", "rules/offer", "attacks", "identity/secrets", "history?range=day", "machines", "metrics-access"} {
		r.expect(401, "GET", "/api/v1/"+path, "")
	}
	r.expect(401, "PUT", "/api/v1/identity/secrets", "{}")
	for _, path := range []string{"identity/lookup", "publish", "discard", "certificates", "snapshots/1/rollback", "engine/restart", "update/1.0.0", "users", "users/x/password", "rules/file", "rules/offer/4.26.0", "rules/pack/4.26.0/use", "rules/pack/4.26.0/trial"} {
		r.expect(401, "POST", "/api/v1/"+path, "{}")
	}
}

func TestRoles(t *testing.T) {
	r := newRig(t)
	r.setUp()
	u, err := r.store.UserByName(t.Context(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.store.CreateUser(t.Context(), store.User{ID: "other", Name: "other", Role: auth.RoleAdmin}); err != nil { // one must remain
		t.Fatal(err)
	}
	for role, want := range map[string][4]int{ // read draft, publish, install update, look up a provider
		auth.RoleReader:   {200, 403, 403, 403},
		auth.RoleOperator: {200, 200, 403, 403},
		auth.RoleAdmin:    {200, 200, 409, 422}, // 409: this test has no launcher
	} {
		if err := r.store.SetRole(t.Context(), u.ID, role); err != nil {
			t.Fatal(err)
		}
		r.expect(want[0], "GET", "/api/v1/draft", "")
		r.expect(want[1], "POST", "/api/v1/publish", `{"comment":""}`)
		r.expect(want[2], "POST", "/api/v1/update/1.0.0", "")
		r.expect(want[3], "POST", "/api/v1/identity/lookup", `{"issuer":"x"}`)
	}
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	r := newRig(t)
	r.setUp()
	for _, h := range [][]string{{"Sec-Fetch-Site", "cross-site"}, {"Origin", "https://evil.test"}} {
		if status, _, _ := r.call(r.client, "POST", "/api/v1/publish", `{"comment":""}`, h...); status != 403 {
			t.Errorf("%v: %d", h, status)
		}
	}
}

func TestSignInIsThrottled(t *testing.T) {
	r := newRig(t)
	r.stopClock()
	r.setUp()
	other := r.browser()
	for range 5 {
		if status, _, _ := r.call(other, "POST", "/api/v1/session", `{"name":"admin","password":"wrong"}`); status != 401 {
			t.Fatalf("wrong password: %d", status)
		}
	}
	if status, out, _ := r.call(other, "POST", "/api/v1/session", `{"name":"admin","password":"`+password+`"}`); status != 429 {
		t.Errorf("after five failures: %d %s", status, out)
	}
}

func TestPasswordChangeEndsSessions(t *testing.T) {
	r := newRig(t)
	r.setUp()
	other := r.browser()
	if status, _, _ := r.call(other, "POST", "/api/v1/session", `{"name":"ADMIN ","password":"`+password+`"}`); status != 200 {
		t.Fatalf("second sign-in: %d", status)
	}
	r.expect(403, "PUT", "/api/v1/me/password", `{"current":"wrong","new":"another long password"}`)
	r.expect(204, "PUT", "/api/v1/me/password", `{"current":"`+password+`","new":"another long password"}`)
	if status, _, _ := r.call(other, "GET", "/api/v1/me", ""); status != 401 {
		t.Errorf("the other session survived: %d", status)
	}
}
