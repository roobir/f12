package acme

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
)

func newManager(t *testing.T) (*Manager, *int) {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	s := storetest.Open(t, t.TempDir(), box)
	published := 0
	return NewManager(s, func(context.Context) error { published++; return nil }), &published
}

func only(t *testing.T, m *Manager) store.Certificate {
	t.Helper()
	list, err := m.store.Certificates(t.Context())
	if err != nil || len(list) != 1 {
		t.Fatalf("%v %v", list, err)
	}
	return list[0]
}

func TestDue(t *testing.T) {
	pair, err := certs.SelfSigned("a.test")
	if err != nil {
		t.Fatal(err)
	}
	c := store.Certificate{Chain: string(pair.Chain)}
	life := pair.Leaf.NotAfter.Sub(pair.Leaf.NotBefore)
	if due(c, time.Now()) || !due(c, pair.Leaf.NotAfter.Add(-life/4)) {
		t.Error("renewal does not start in the last third of the certificate's life")
	}
	if !due(store.Certificate{}, time.Now()) || due(store.Certificate{RetryAt: time.Now().Add(time.Hour).Unix()}, time.Now()) {
		t.Error("a new certificate must be ordered at once, a failed one only after its wait")
	}
}

func TestSecretsAreKeptButNotShown(t *testing.T) {
	m, _ := newManager(t)
	a := Account{Provider: "cloudflare", Fields: map[string]string{"token": "s3cret"}}
	if err := m.SetAccount(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	stored, err := m.Account(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shown, _ := json.Marshal(stored.Redacted()); strings.Contains(string(shown), "s3cret") {
		t.Errorf("the token is visible: %s", shown)
	}
	if err := m.SetAccount(t.Context(), Account{Provider: "cloudflare", Email: "new@example.test", Fields: map[string]string{}}); err != nil {
		t.Fatal(err)
	}
	if stored, _ = m.Account(t.Context()); stored.Fields["token"] != "s3cret" || stored.Email != "new@example.test" {
		t.Errorf("editing the address lost the token: %+v", stored)
	}
	if err := m.SetAccount(t.Context(), Account{Provider: "desec", Fields: map[string]string{}}); err == nil {
		t.Error("another provider inherited the token")
	}
}
