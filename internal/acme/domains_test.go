package acme

// Which DNS service gets which name, and whose secrets are kept.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/challenge"
)

type fake struct {
	asked *string
	name  string
	wait  time.Duration
}

func (f fake) Present(context.Context, string, string, string) error { *f.asked = f.name; return nil }
func (f fake) CleanUp(context.Context, string, string, string) error { *f.asked = f.name; return nil }
func (f fake) Timeout() (time.Duration, time.Duration)               { return f.wait, time.Second }

func TestTheMostSpecificDomainWins(t *testing.T) {
	asked := ""
	b := byDomain{rest: fake{&asked, "rest", time.Minute}, services: nil}
	b.services = map[string]challenge.Provider{"else.test": fake{&asked, "else", 5 * time.Minute}, "lab.else.test": fake{&asked, "lab", time.Minute}}
	for name, want := range map[string]string{"a.test": "rest", "else.test": "else", "b.a.Else.test": "else", "x.lab.else.test": "lab", "someelse.test": "rest"} {
		for _, step := range []func(context.Context, string, string, string) error{b.Present, b.CleanUp} {
			if asked = ""; step(t.Context(), name, "", "") != nil || asked != want {
				t.Errorf("%s went to %q, want %q", name, asked, want)
			}
		}
	}
	if wait, _ := b.Timeout(); wait != 5*time.Minute {
		t.Errorf("the slowest service gets only %v", wait)
	}
}

func TestSecretsOfServices(t *testing.T) {
	m, _ := newManager(t)
	token := func(s string) map[string]string { return map[string]string{"token": s} }
	save := func(services ...Service) error {
		return m.SetAccount(t.Context(), Account{Provider: "cloudflare", Fields: token("s3cret-main"), Services: services})
	}
	if err := save(Service{"1", []string{"b.test"}, "desec", token("s3cret-b")}, Service{"2", []string{"c.test"}, "desec", token("s3cret-c")}); err != nil {
		t.Fatal(err)
	}
	if err := save(Service{"2", []string{"c.test", "d.test"}, "desec", token("")}); err != nil { // the first one is gone
		t.Fatal(err)
	}
	a, err := m.Account(t.Context())
	if err != nil || a.Services[0].Fields["token"] != "s3cret-c" {
		t.Errorf("%v %+v", err, a)
	}
	if shown, _ := json.Marshal(a.Redacted()); strings.Contains(string(shown), "s3cret") {
		t.Errorf("a token is visible: %s", shown)
	}
	twice := Service{"3", []string{"e.test"}, "desec", token("x")}
	if err := save(twice, Service{"3", []string{"f.test"}, "desec", token("y")}); err == nil {
		t.Error("two services have the same ID")
	}
	for want, s := range map[string]Service{
		"credentials": {"3", []string{"e.test"}, "desec", token("")}, "not a domain": {"3", []string{"*.e.test"}, "desec", token("x")},
		"two DNS": {"3", []string{"e.test", "e.test"}, "desec", token("x")}, "enter the domains": {"3", nil, "desec", token("x")}} {
		if err := save(s); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, want %q", err, want)
		}
	}
}

func TestSecretsStayWithTheirAddress(t *testing.T) {
	old := &Account{Provider: "webhook", Fields: map[string]string{"url": "https://a.test", "username": "u", "password": "s3cret"}}
	for address, want := range map[string]string{"https://a.test": "s3cret", "https://b.test": ""} {
		a := &Account{Provider: "webhook", Fields: map[string]string{"url": address, "username": "u", "password": ""}}
		if a.keepSecrets(old); a.Fields["password"] != want {
			t.Errorf("%s gets %q", address, a.Fields["password"])
		}
	}
}
