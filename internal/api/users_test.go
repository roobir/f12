package api

// User management, from adding someone to their own first password.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
)

func (r *rig) handover(path, body string) handover {
	r.t.Helper()
	var h handover
	if err := json.Unmarshal([]byte(r.expect(200, "POST", path, body)), &h); err != nil || h.Password == "" {
		r.t.Fatalf("no password handed over: %+v %v", h, err)
	}
	return h
}

func (r *rig) signInAs(name, pass string, want int) *http.Client {
	r.t.Helper()
	c := r.browser()
	body, _ := json.Marshal(map[string]string{"name": name, "password": pass})
	if status, out, _ := r.call(c, "POST", "/api/v1/session", string(body)); status != want {
		r.t.Fatalf("sign in as %s: %d instead of %d: %s", name, status, want, out)
	}
	return c
}

func (r *rig) userID(name string) string {
	r.t.Helper()
	u, err := r.store.UserByName(r.t.Context(), name)
	if err != nil {
		r.t.Fatal(err)
	}
	return u.ID
}

func TestATemporaryPasswordOnlyLetsYouChooseYourOwn(t *testing.T) {
	r := newRig(t)
	r.setUp()
	h := r.handover("/api/v1/users", `{"name":"Anna","role":"admin"}`)
	anna := r.signInAs("anna", h.Password, 200)
	for _, c := range [][3]string{{"GET", "me", ""}, {"GET", "draft", ""}, {"GET", "live", ""}, {"GET", "users", ""}, {"POST", "publish", "{}"}, {"PUT", "me/view", `{"view":"quick"}`}} {
		want := 403
		if c[1] == "me" {
			want = 200
		}
		if status, out, _ := r.call(anna, c[0], "/api/v1/"+c[1], c[2]); status != want {
			t.Errorf("%s with a temporary password: %d %s", c[1], status, out)
		}
	}
	change := func(next string) int {
		body, _ := json.Marshal(map[string]string{"current": h.Password, "new": next})
		status, _, _ := r.call(anna, "PUT", "/api/v1/me/password", string(body))
		return status
	}
	if got := change(h.Password); got != 400 {
		t.Errorf("keeping the temporary password: %d", got)
	}
	if got := change("anna's own password"); got != 204 {
		t.Errorf("choosing a password: %d", got)
	}
	r.signInAs("anna", h.Password, 401)
	anna = r.signInAs("anna", "anna's own password", 200)
	if status, _, _ := r.call(anna, "GET", "/api/v1/users", ""); status != 200 {
		t.Errorf("an administrator with an own password: %d", status)
	}
}

func TestAnExpiredTemporaryPassword(t *testing.T) {
	r := newRig(t)
	r.setUp()
	h := r.handover("/api/v1/users", `{"name":"anna","role":"reader"}`)
	if err := r.store.SetPassword(t.Context(), r.userID("anna"), auth.Hash(h.Password), 1); err != nil {
		t.Fatal(err)
	}
	r.signInAs("anna", h.Password, 401)
}

func TestManagingUsers(t *testing.T) {
	r := newRig(t)
	r.setUp()
	first := r.handover("/api/v1/users", `{"name":"anna","role":"operator"}`)
	anna, id := r.signInAs("anna", first.Password, 200), r.userID("anna")
	r.expect(409, "POST", "/api/v1/users", `{"name":"ANNA","role":"reader"}`)
	r.expect(400, "POST", "/api/v1/users", `{"name":"ben","role":"root"}`)
	for _, bad := range []string{"", "two words", "аnna", `a\nb`, strings.Repeat("a", 65)} { // the third has a Cyrillic letter
		r.expect(400, "POST", "/api/v1/users", `{"name":"`+bad+`","role":"reader"}`)
	}
	r.expect(204, "PUT", "/api/v1/users/"+id+"/role", `{"role":"auditor"}`)
	second := r.handover("/api/v1/users/"+id+"/password", "")
	if status, _, _ := r.call(anna, "GET", "/api/v1/me", ""); status != 401 {
		t.Errorf("the session survived a password reset: %d", status)
	}
	r.signInAs("anna", first.Password, 401)
	r.signInAs("anna", second.Password, 200)
	list := r.expect(200, "GET", "/api/v1/users", "")
	if !strings.Contains(list, `"role":"auditor"`) || strings.Contains(list, "argon2") {
		t.Errorf("list of users: %s", list)
	}
	r.expect(204, "DELETE", "/api/v1/users/"+id, "")
	r.expect(404, "DELETE", "/api/v1/users/"+id, "")
	r.signInAs("anna", second.Password, 401)
	log := r.expect(200, "GET", "/api/v1/audit", "")
	for _, want := range []string{"anna as operator", "anna from operator to auditor", "reset password", "deleted user"} {
		if !strings.Contains(log, want) {
			t.Errorf("the audit log lacks %q", want)
		}
	}
	if strings.Contains(log, first.Password) || strings.Contains(log, second.Password) {
		t.Error("the audit log contains a password")
	}
}

func TestNobodyManagesTheirOwnAccountOrWithoutTheRole(t *testing.T) {
	r := newRig(t)
	r.setUp()
	me := "/api/v1/users/" + r.userID("admin")
	r.expect(409, "DELETE", me, "")
	r.expect(409, "PUT", me+"/role", `{"role":"reader"}`)
	r.expect(409, "POST", me+"/password", "")
	if err := r.store.CreateUser(t.Context(), store.User{ID: "op", Name: "op", Password: auth.Hash(password), Role: auth.RoleOperator}); err != nil {
		t.Fatal(err)
	}
	op := r.signInAs("op", password, 200)
	for _, c := range [][3]string{{"GET", "/api/v1/users", ""}, {"POST", "/api/v1/users", `{"name":"x","role":"admin"}`}, {"PUT", "/api/v1/users/op/role", `{"role":"admin"}`}, {"DELETE", me, ""}, {"POST", me + "/password", ""}} {
		if status, _, _ := r.call(op, c[0], c[1], c[2]); status != 403 {
			t.Errorf("an operator may %s %s: %d", c[0], c[1], status)
		}
	}
}
