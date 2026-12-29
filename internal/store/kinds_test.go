package store

import (
	"encoding/json"
	"testing"

	"github.com/roobir/f12/internal/model"
)

// A kind that is missing from one of the lists would be lost by a rollback or an import.
func TestEveryKindSurvivesReplacingTheDraft(t *testing.T) {
	s := open(t, t.TempDir())
	c := &model.Config{
		Monitors:  []model.Monitor{{ID: "m", Name: "m", Kind: "tcp", Interval: 1, Timeout: 1, Rise: 1, Fall: 1}},
		Pools:     []model.Pool{{ID: "p", Name: "p", Algorithm: "random", Members: []model.Member{{Address: "192.0.2.1", Port: 80, State: model.MemberEnabled}}}},
		Rewrites:  []model.RewriteProfile{{ID: "r", Name: "r", Match: "a.test", To: "b.test"}},
		TLS:       []model.TLSProfile{{ID: "t", Name: "t", MinVersion: "1.3"}},
		WAF:       []model.WAFProfile{{ID: "w", Name: "w", Paranoia: 2, Threshold: 5, BodyKB: 64}},
		Apps:      []model.App{{ID: "a", Name: "a", Parts: []model.AppPart{{PathKind: "prefix", Path: "/a", Body: true}}}},
		Endpoints: []model.EndpointList{{ID: "e", Name: "e", Endpoints: []model.Endpoint{{Path: "/", Methods: []string{"GET"}}}}},
		Scripts:   []model.Script{{ID: "l", Name: "l", Source: "function envoy_on_request(h) end"}},
		Identity: []model.IdentityProvider{{ID: "i", Name: "i", Issuer: "https://i.test", ClientID: "c", Groups: "groups",
			AuthorizationURL: "https://i.test/a", TokenURL: "https://i.test/t", KeysURL: "https://i.test/k"}},
		Sites: []model.Site{{ID: "s", Name: "s", Kind: model.KindHTTP, Hostnames: []string{"a.test"}, PoolID: "p"}},
	}
	if err := s.ReplaceDraft(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	objects, err := s.Objects(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, o := range objects {
		seen[o.Kind] = true
	}
	for _, k := range Kinds {
		if !seen[k] {
			t.Errorf("%s got lost", k)
		}
	}
	got, err := s.Draft(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(c.WAF)
	if b, _ := json.Marshal(got.WAF); string(a) != string(b) {
		t.Errorf("%s became %s", a, b)
	}
}
