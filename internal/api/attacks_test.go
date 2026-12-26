package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/auth"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/waf/attack"
)

func TestAttacksNeedAnAuditor(t *testing.T) {
	r := newRig(t)
	r.setUp()
	now := time.Now().UnixMilli()
	sql := []attack.Rule{{ID: 942100, Message: "SQL"}, {ID: 942100, Message: "SQL"}, {ID: 949110, Message: "score"}}
	events := []attack.Event{{At: now, Site: "s", Blocked: true, Client: "192.0.2.7", Request: "48cf3a7a-06b5-475b-a55a-af34af056481", Rules: sql}, {At: now, Site: "s", Path: `/"request":"48cf3a7a-06b5-475b-a55a-af34af056481"`, Rules: sql}, {At: now, Site: "other"}}
	if err := r.store.AddAttacks(t.Context(), "", events); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"": 3, "?site=s": 2, "?site=s&blocked=true": 1, "?blocked=false": 2, "?before=2": 1,
		"?request=48cf3a7a-06b5-475b-a55a-af34af056481": 1, "?request=48cf3a7a-06b5-475b-a55a-af34af056480": 0} {
		code, body, _ := r.call(r.client, "GET", "/api/v1/attacks"+query, "")
		var got []store.Attack
		if err := json.Unmarshal([]byte(body), &got); code != 200 || err != nil || len(got) != want {
			t.Errorf("%q: %d, %d events, %v", query, code, len(got), err)
		}
	}
	for _, query := range []string{"?before=x", "?blocked=maybe", "?request=%25"} {
		if code, _, _ := r.call(r.client, "GET", "/api/v1/attacks"+query, ""); code != 400 {
			t.Errorf("%q: %d", query, code)
		}
	}
	if out := r.expect(200, "GET", "/api/v1/attacks/report/s", ""); !strings.Contains(out, `"requests":1,"visitors":1`) {
		t.Errorf("the report counts what was only reported: %s", out)
	}
	if out := r.expect(200, "GET", "/api/v1/attacks/rules/s", ""); !strings.Contains(out, `[{"id":942100,"message":"SQL","requests":2}]`) {
		t.Errorf("the rules that hit most: %s", out)
	}
	r.expect(404, "POST", "/api/v1/attacks/test/gone", "")
	h := r.handover("/api/v1/users", `{"name":"anna","role":"reader"}`)
	if err := r.store.SetPassword(t.Context(), r.userID("anna"), auth.Hash(h.Password), 0); err != nil {
		t.Fatal(err)
	}
	reader := r.signInAs("anna", h.Password, 200)
	if code, _, _ := r.call(reader, "GET", "/api/v1/attacks/report/s", ""); code != 403 {
		t.Errorf("a reader sees the report: %d", code)
	}
	if code, body, _ := r.call(reader, "GET", "/api/v1/attacks", ""); code != 403 || strings.Contains(body, "192.0.2.7") {
		t.Errorf("a reader sees visitors' addresses: %d", code)
	}
	if code, body, _ := r.call(reader, "GET", "/api/v1/attacks/counts", ""); code != 200 || !strings.Contains(body, `"blocked":1`) {
		t.Errorf("a reader does not see the counts: %d %s", code, body)
	}
}
