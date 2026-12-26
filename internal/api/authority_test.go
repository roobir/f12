package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func (r *rig) read(v any, method, path, body string) {
	r.t.Helper()
	if err := json.Unmarshal([]byte(r.expect(200, method, path, body)), v); err != nil {
		r.t.Fatal(err)
	}
}

type seen struct {
	ID, Source string
	NotAfter   int64
	Sites      []siteRef
	Chain      []struct {
		Names          []string
		SHA256, Issuer string
	}
}

func TestCertificatesWithoutAPublicAuthority(t *testing.T) {
	r := newRig(t)
	r.setUp()
	if err := r.store.ReplaceDraft(t.Context(), &model.Config{Pools: []model.Pool{{ID: "p", Name: "p", Algorithm: "round_robin", Members: []model.Member{{Address: "192.0.2.1", Port: 80, Weight: 1, State: "enabled"}}}},
		Sites: []model.Site{{ID: "s", Name: "git", Enabled: true, Kind: model.KindHTTP, Hostnames: []string{"git.home.example"}, PoolID: "p"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.api.Control.Commit(t.Context(), "test", ""); err != nil && !strings.Contains(err.Error(), "confirmed") {
		t.Fatal(err)
	}
	names := `{"names":["*.Home.example"]}`
	r.expect(422, "POST", "/api/v1/certificates/own", names) // no authority yet
	r.expect(422, "PUT", "/api/v1/authority", `{"domains":["com"]}`)
	if out := r.expect(200, "PUT", "/api/v1/authority", `{"name":"Test","domains":["home.example"]}`); strings.Contains(out, "PRIVATE") || !strings.Contains(out, "F12 sites: Test") {
		t.Fatalf("the authority: %s", out)
	}
	r.expect(422, "POST", "/api/v1/certificates/own", `{"names":["bank.test"]}`)
	var own, self, detail seen
	r.read(&own, "POST", "/api/v1/certificates/own", names)
	r.expect(422, "POST", "/api/v1/certificates/self", `{"names":["192.0.2.9"],"days":0}`)
	r.read(&self, "POST", "/api/v1/certificates/self", `{"names":["192.0.2.9"],"days":825}`)
	r.expect(422, "DELETE", "/api/v1/authority", "")

	text := r.expect(200, "GET", "/api/v1/certificates/"+own.ID, "")
	if err := json.Unmarshal([]byte(text), &detail); err != nil || strings.Contains(text, "PRIVATE") {
		t.Fatalf("%v: %s", err, text)
	}
	if len(detail.Sites) != 1 || detail.Sites[0].Name != "git" || detail.Chain[0].Issuer != "F12 sites: Test" || detail.Chain[0].Names[0] != "*.home.example" {
		t.Errorf("%+v", detail)
	}
	var list []seen
	r.read(&list, "GET", "/api/v1/certificates", "")
	slices.SortFunc(list, func(a, b seen) int { return strings.Compare(a.Source, b.Source) }) // both are from the same second
	if len(list) != 2 || len(list[0].Sites) != 1 || len(list[1].Sites) != 0 || list[1].Source != store.SourceSelf {
		t.Errorf("the list: %+v", list)
	}

	// Nothing answers for this proxy, which is not the same as another certificate.
	r.api.HTTPS = "127.0.0.1:1"
	var shown []servedName
	r.read(&shown, "GET", "/api/v1/certificates/"+own.ID+"/served", "")
	if len(shown) != 1 || shown[0] != (servedName{"", "git.home.example", "none"}) {
		t.Errorf("served: %+v", shown)
	}

	r.expect(409, "POST", "/api/v1/certificates/"+own.ID+"/renew", "")
	var again seen
	r.read(&again, "POST", "/api/v1/certificates/"+self.ID+"/renew", "")
	if again.ID != self.ID || again.NotAfter < self.NotAfter {
		t.Errorf("renewed: %+v, was %+v", again, self)
	}
}

func TestInspectBeforeImporting(t *testing.T) {
	r := newRig(t)
	r.setUp()
	first := r.ask("/api/v1/certificates/requests", `{"names":["pay.example.test"],"kind":"ecdsa-p256"}`)
	var in struct{ Chain string }
	if err := json.Unmarshal([]byte(signed(t, first.CSR)), &in); err != nil {
		t.Fatal(err)
	}
	var out struct {
		Problem string
		Chain   []struct{ Names []string }
	}
	r.read(&out, "POST", "/api/v1/certificates/inspect", fmt.Sprintf(`{"chain":%q}`, in.Chain))
	if out.Problem != "" || out.Chain[0].Names[0] != "pay.example.test" {
		t.Errorf("%+v", out)
	}
	r.read(&out, "POST", "/api/v1/certificates/inspect", fmt.Sprintf(`{"chain":%q,"key":"nonsense"}`, in.Chain))
	if out.Problem == "" {
		t.Error("a wrong key was not noticed")
	}
	r.expect(422, "POST", "/api/v1/certificates/inspect", `{"chain":"nonsense"}`)
	if list, _ := r.store.Certificates(t.Context()); len(list) != 1 {
		t.Error("looking at a certificate stored it")
	}
}
