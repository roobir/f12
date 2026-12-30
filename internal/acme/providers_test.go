package acme

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/challenge"

	"github.com/roobir/f12/internal/certs"
)

// filled is a plausible value for every field that is checked for its form.
func filled(t *testing.T, p Provider) map[string]string {
	t.Helper()
	pair, err := certs.SelfSigned("ca.test")
	if err != nil {
		t.Fatal(err)
	}
	special := map[string]string{"gcloud key": `{"type":"service_account","project_id":"p","client_email":"a@p.test","private_key":"x","token_uri":"https://t.test"}`,
		"infoblox ca": string(pair.Chain), "webhook url": "https://hook.test", "ovh endpoint": "ovh-eu", "rfc2136 nameserver": "192.0.2.1:53",
		"rfc2136 algorithm": "hmac-sha256.", "rfc2136 secret": "c2VjcmV0", "azuredns tenant": "11111111-1111-1111-1111-111111111111"}
	out := map[string]string{}
	for _, f := range p.Fields {
		out[f.Name] = "value"
		if v := special[p.ID+" "+f.Name]; v != "" {
			out[f.Name] = v
		}
	}
	return out
}

func TestEveryProviderCanBeMade(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Providers {
		if seen[p.ID] {
			t.Errorf("%s is there twice", p.ID)
		}
		seen[p.ID] = true
		if _, err := makeProvider(p.ID, filled(t, p)); err != nil {
			t.Errorf("%s: %v", p.ID, err)
		}
	}
	if len(seen) != 17 || Providers[0].ID != "cloudflare" || Providers[len(Providers)-1].ID != "webhook" {
		t.Errorf("%d providers, from %s to %s", len(seen), Providers[0].ID, Providers[len(Providers)-1].ID)
	}
}

// Without this, a library would look for access elsewhere on the machine.
func TestNewProvidersNeedTheirFields(t *testing.T) {
	for _, p := range append(append([]Provider{}, clouds...), registrars...) {
		for _, f := range p.Fields {
			fields := filled(t, p)
			delete(fields, f.Name)
			_, err := makeProvider(p.ID, fields)
			if optional := strings.Contains(f.Label, "optional") || strings.Contains(f.Label, " if "); optional != (err == nil) {
				t.Errorf("%s without %s: %v", p.ID, f.Name, err)
			}
			if err != nil && !strings.Contains(err.Error(), f.Label) {
				t.Errorf("%s does not say that %s is missing: %v", p.ID, f.Label, err)
			}
		}
	}
}

// The library would stop checking the certificate of Infoblox.
func TestDamagedAuthorityIsRefused(t *testing.T) {
	fields := map[string]string{"host": "grid.test", "username": "u", "password": "p", "ca": "-----BEGIN CERTIFICATE-----\nbroken\n-----END CERTIFICATE-----"}
	if _, err := makeProvider("infoblox", fields); err == nil {
		t.Error("a damaged certificate authority was accepted")
	}
}

func TestSlowProvidersGetMoreTime(t *testing.T) {
	quick := Account{Provider: "cloudflare", Fields: map[string]string{"token": "t"}}
	if got := quick.patience(); got != orderLimit {
		t.Errorf("Cloudflare: %s", got)
	}
	slow := quick
	slow.Services = []Service{{ID: "1", Domains: []string{"slow.test"}, Provider: "namecheap",
		Fields: map[string]string{"user": "u", "key": "k", "address": "192.0.2.1"}}}
	if got := slow.patience(); got < time.Hour {
		t.Errorf("Namecheap needs up to an hour, but the order ends after %s", got)
	}
}

// An outage of one service must not stop certificates that another one proves.
func TestLazyProviderAsksOnlyWhenNeeded(t *testing.T) {
	outage, asked := errors.New("no answer"), 0
	l := newLazy(time.Minute, time.Second, func() (challenge.Provider, error) { asked++; return nil, outage })
	if timeout, _ := l.Timeout(); timeout != time.Minute || asked != 0 {
		t.Errorf("asked %d times before the first record, timeout %s", asked, timeout)
	}
	if err := l.Present(t.Context(), "a.test", "token", "key"); !errors.Is(err, outage) {
		t.Errorf("the first record does not say what is wrong: %v", err)
	}
	if err := l.CleanUp(t.Context(), "a.test", "token", "key"); !errors.Is(err, outage) || asked != 1 {
		t.Errorf("asked %d times: %v", asked, err)
	}
	p, err := makeProvider("azuredns", map[string]string{"tenant": "t", "client": "c", "secret": "s"})
	if _, ok := p.(lazy); !ok || err != nil {
		t.Errorf("Azure is asked before it is needed: %T %v", p, err)
	}
}
