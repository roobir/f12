package acme

// A real ACME order against Pebble, the test server of Let's Encrypt.

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/challenge/dns01"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/store"
)

// TestWildcardFromPebble runs a real order against Let's Encrypt's test server. Set
// F12_PEBBLE to the directory with the pebble and pebble-challtestsrv binaries.
func TestWildcardFromPebble(t *testing.T) {
	bin := os.Getenv("F12_PEBBLE")
	if bin == "" {
		t.Skip("F12_PEBBLE is not set")
	}
	api := startPebble(t, bin)
	var mu sync.Mutex
	asked := map[string]string{} // which service got the record of a name
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var record struct{ FQDN, Value string }
		_ = json.NewDecoder(r.Body).Decode(&record)
		service, step := path.Split(r.URL.Path)
		mu.Lock()
		asked[record.FQDN] = service
		mu.Unlock()
		to := map[string]string{"present": "/set-txt", "cleanup": "/clear-txt"}[step]
		body, _ := json.Marshal(map[string]string{"host": record.FQDN, "value": record.Value})
		res, err := http.Post(api+to, "application/json", strings.NewReader(string(body)))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		res.Body.Close()
	}))
	t.Cleanup(hook.Close)
	m, published := newManager(t)
	m.httpClient = &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	// The servers of the zone cannot be asked here, as they need port 53. But a resolver without the record must not matter.
	m.challengeOptions = []dns01.ChallengeOption{dns01.WrapPreCheck(func(ctx context.Context, _, fqdn, _ string, check dns01.PreCheckFunc) (bool, error) {
		if _, err := check(ctx, fqdn, "a value that no resolver has"); err == nil || !strings.HasPrefix(err.Error(), "authoritative") {
			t.Errorf("waiting for the record: %v; want only the servers of the zone to count", err)
		}
		return true, nil
	})}

	names := []string{"*.f12.test", "else.test", "f12.test"}
	pending := store.Certificate{ID: "c", Names: names, Source: store.SourceACME, Status: store.CertPending, KeyKind: certs.ECDSA384}
	if err := m.store.PutCertificate(t.Context(), pending); err != nil {
		t.Fatal(err)
	}
	account := Account{Email: "a@f12.test", Directory: "https://127.0.0.1:14000/dir", Provider: "webhook",
		Fields: map[string]string{"url": "http://127.0.0.1:1"}, Resolvers: []string{"127.0.0.1:8053"}}
	if err := m.SetAccount(t.Context(), account); err != nil {
		t.Fatal(err)
	}
	if err := m.check(t.Context()); err != nil {
		t.Fatal(err)
	}
	if c := only(t, m); c.LastError == "" || c.Failures != 1 || c.RetryAt <= time.Now().Unix() || *published != 0 {
		t.Errorf("after a failed order: %+v", c)
	}

	account.Fields["url"] = hook.URL + "/main"
	account.Services = []Service{{ID: "1", Domains: []string{"else.test"}, Provider: "webhook", Fields: map[string]string{"url": hook.URL + "/else"}}}
	if err := m.SetAccount(t.Context(), account); err != nil {
		t.Fatal(err)
	}
	if err := m.store.PutCertificate(t.Context(), pending); err != nil { // what "Retry now" does
		t.Fatal(err)
	}
	if err := m.check(t.Context()); err != nil {
		t.Fatal(err)
	}
	c := only(t, m)
	if c.Status != store.CertReady || c.LastError != "" || *published != 1 {
		t.Fatalf("after a good order: %+v, published %d times", c, *published)
	}
	key, _ := m.store.Secret(t.Context(), store.KeySecret("c")) // without it, Parse fails
	pair, err := certs.Parse([]byte(c.Chain), key)
	if err != nil {
		t.Fatal(err)
	}
	if kind, _, _, _ := certs.Again(pair.Chain); kind != certs.ECDSA384 {
		t.Errorf("the key is %s", kind)
	}
	if got := slices.Sorted(slices.Values(pair.Leaf.DNSNames)); !slices.Equal(got, names) {
		t.Errorf("certificate is for %v", got)
	}
	want := map[string]string{"_acme-challenge.f12.test.": "/main/", "_acme-challenge.else.test.": "/else/"}
	if !maps.Equal(asked, want) {
		t.Errorf("records went to %v, want %v", asked, want)
	}
}

func startPebble(t *testing.T, bin string) (challengeAPI string) {
	t.Helper()
	dir := t.TempDir()
	pair, err := certs.SelfSigned("localhost")
	if err != nil {
		t.Fatal(err)
	}
	config, _ := json.Marshal(map[string]any{"pebble": map[string]any{"listenAddress": "127.0.0.1:14000", "managementListenAddress": "127.0.0.1:15000",
		"certificate": filepath.Join(dir, "cert"), "privateKey": filepath.Join(dir, "key"), "httpPort": 5002, "tlsPort": 5001,
		"profiles": map[string]any{"default": map[string]any{"description": "test", "validityPeriod": 7776000}}}})
	for name, body := range map[string][]byte{"cert": pair.Chain, "key": pair.Key, "config": config} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(name string, args ...string) {
		cmd := exec.Command(filepath.Join(bin, name), args...)
		cmd.Env = append(os.Environ(), "PEBBLE_VA_NOSLEEP=1", "PEBBLE_WFE_NONCEREJECT=0")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	}
	run("pebble-challtestsrv", "-dnsserver", "127.0.0.1:8053", "-management", "127.0.0.1:8055", "-http01", "", "-https01", "", "-tlsalpn01", "", "-doh", "")
	run("pebble", "-config", filepath.Join(dir, "config"), "-dnsserver", "127.0.0.1:8053")
	for range 100 {
		if c, err := tls.Dial("tcp", "127.0.0.1:14000", &tls.Config{InsecureSkipVerify: true}); err == nil {
			c.Close()
			return "http://127.0.0.1:8055"
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("pebble did not start")
	return ""
}
