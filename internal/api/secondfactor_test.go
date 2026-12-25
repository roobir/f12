package api

// One-time codes from setting them up to losing the phone.

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// app is an authenticator app, written apart from the code under test. ahead looks into the future,
// which gives a test two codes that F12 accepts at the same moment.
func app(t *testing.T, secret string, ahead int64) string {
	t.Helper()
	key, err := base32.StdEncoding.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha1.New, key)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(time.Now().Unix()/30+ahead)))
	sum := mac.Sum(nil)
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[sum[19]&15:])&0x7fffffff%1000000)
}

func body(fields ...string) string {
	m := map[string]string{}
	for i := 0; i < len(fields); i += 2 {
		m[fields[i]] = fields[i+1]
	}
	b, _ := json.Marshal(m)
	return string(b)
}

const factorPath = "/api/v1/me/second-factor"

// enable turns codes on for the administrator.
func (r *rig) enable() (secret string, recovery []string) {
	r.t.Helper()
	var state factorState
	if err := json.Unmarshal([]byte(r.expect(200, "GET", factorPath, "")), &state); err != nil || state.On || state.Secret == "" {
		r.t.Fatalf("before setting up: %+v %v", state, err)
	}
	r.expect(403, "POST", factorPath, body("password", "wrong", "secret", state.Secret, "code", app(r.t, state.Secret, 0)))
	r.expect(400, "POST", factorPath, body("password", password, "secret", state.Secret, "code", "12345"))
	var made recoveryAnswer
	out := r.expect(200, "POST", factorPath, body("password", password, "secret", state.Secret, "code", app(r.t, state.Secret, 0)))
	if err := json.Unmarshal([]byte(out), &made); err != nil || len(made.Recovery) != 10 {
		r.t.Fatalf("recovery codes: %s %v", out, err)
	}
	return state.Secret, made.Recovery
}

func (r *rig) signIn(code string) (int, string, *http.Client) {
	r.t.Helper()
	c := r.browser()
	status, out, _ := r.call(c, "POST", "/api/v1/session", body("name", "admin", "password", password, "code", code))
	return status, out, c
}

func TestSigningInWithCodes(t *testing.T) {
	r := newRig(t)
	r.setUp()
	_, _, before := r.signIn("")
	secret, recovery := r.enable()
	if status, _, _ := r.call(before, "GET", "/api/v1/me", ""); status != 401 {
		t.Errorf("a session from before the codes survived: %d", status)
	}
	if out := r.expect(200, "GET", factorPath, ""); !strings.Contains(out, `"on":true,"recoveryLeft":10`) || strings.Contains(out, "secret") {
		t.Errorf("state: %s", out)
	}
	r.expect(409, "POST", factorPath, body("password", password, "secret", secret, "code", app(t, secret, 1)))
	if status, out, _ := r.signIn(""); status != 401 || !strings.Contains(out, `"codeNeeded":true`) {
		t.Errorf("without a code: %d %s", status, out)
	}
	if status, out, _ := r.call(r.browser(), "POST", "/api/v1/session", body("name", "admin", "password", "wrong", "code", app(t, secret, 1))); status != 401 || strings.Contains(out, "codeNeeded") {
		t.Errorf("a wrong password gives away that there are codes: %d %s", status, out)
	}
	code := app(t, secret, 1)
	if status, out, _ := r.signIn(code); status != 200 || strings.Contains(out, secret) {
		t.Fatalf("with a code: %d %s", status, out)
	}
	if status, _, _ := r.signIn(code); status != 401 {
		t.Errorf("the same code again: %d", status)
	}
	if status, _, _ := r.signIn(strings.ToLower(recovery[0])); status != 200 {
		t.Errorf("a recovery code: %d", status)
	}
	if status, _, _ := r.signIn(recovery[0]); status != 401 {
		t.Errorf("a used recovery code: %d", status)
	}
	r.expect(403, "POST", factorPath+"/recovery", body("password", password, "code", recovery[0]))
	r.expect(200, "POST", factorPath+"/recovery", body("password", password, "code", recovery[1]))
	if status, _, _ := r.signIn(recovery[2]); status != 401 {
		t.Errorf("a replaced recovery code: %d", status)
	}
	log := r.expect(200, "GET", "/api/v1/audit", "")
	for _, want := range []string{"turned on one-time codes", "correct password, wrong code", "with a recovery code", "made new recovery codes"} {
		if !strings.Contains(log, want) {
			t.Errorf("the audit log lacks %q", want)
		}
	}
	if strings.Contains(log, secret) || strings.Contains(log, recovery[0]) {
		t.Error("the audit log contains a secret")
	}
}

func TestLongNamesAreNotKept(t *testing.T) {
	r := newRig(t)
	r.setUp()
	long := strings.Repeat("x", 100_000)
	if status, _, _ := r.call(r.browser(), "POST", "/api/v1/session", body("name", long, "password", "p")); status != 401 {
		t.Errorf("a long name: %d", status)
	}
	if log := r.expect(200, "GET", "/api/v1/audit", ""); strings.Contains(log, "xxxx") || !strings.Contains(log, "(no valid name)") {
		t.Error("the audit log holds the long name")
	}
}

func TestGuessingCodesIsThrottled(t *testing.T) {
	r := newRig(t)
	r.stopClock()
	r.setUp()
	_, recovery := r.enable()
	for range 5 { // asking for the code in between does not reset the count
		r.signIn("")
		if status, _, _ := r.signIn("abcdef"); status != 401 {
			t.Fatalf("a wrong code: %d", status)
		}
	}
	if status, out, _ := r.signIn(recovery[0]); status != 429 {
		t.Errorf("after five wrong codes: %d %s", status, out)
	}
}

func TestTurningCodesOff(t *testing.T) {
	r := newRig(t)
	r.setUp()
	_, recovery := r.enable()
	r.expect(403, "POST", factorPath+"/off", body("password", password, "code", "nothing"))
	r.expect(204, "POST", factorPath+"/off", body("password", password, "code", recovery[0]))
	r.expect(409, "POST", factorPath+"/off", body("password", password, "code", recovery[1]))
	if status, _, _ := r.signIn(""); status != 200 {
		t.Errorf("with only the password: %d", status)
	}
}

func TestAnAdministratorHelpsAfterALostPhone(t *testing.T) {
	r := newRig(t)
	r.setUp()
	r.enable()
	id := r.userID("admin")
	r.expect(409, "DELETE", "/api/v1/users/"+id+"/second-factor", "") // not for oneself
	h := r.handover("/api/v1/users", `{"name":"anna","role":"admin"}`)
	anna := r.signInAs("anna", h.Password, 200)
	if status, _, _ := r.call(anna, "PUT", "/api/v1/me/password", body("current", h.Password, "new", "anna's own password")); status != 204 {
		t.Fatalf("choosing a password: %d", status)
	}
	anna = r.signInAs("anna", "anna's own password", 200)
	if status, out, _ := r.call(anna, "DELETE", "/api/v1/users/"+id+"/second-factor", ""); status != 204 {
		t.Fatalf("turning codes off for someone else: %d %s", status, out)
	}
	r.expect(401, "GET", "/api/v1/me", "")
	if status, _, _ := r.signIn(""); status != 200 {
		t.Errorf("signing in afterwards: %d", status)
	}
}
