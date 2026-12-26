package bundle

// size-exception: the round trip and its variations share one set of helpers.

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"filippo.io/age"

	"github.com/roobir/f12/internal/acme"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
)

const passphrase = "a passphrase for tests"

type side struct {
	st *store.Store
	m  *acme.Manager
}

func newSide(t *testing.T) side {
	t.Helper()
	dir := t.TempDir()
	box, err := secrets.KeySource{Generated: filepath.Join(dir, "key")}.Box()
	if err != nil {
		t.Fatal(err)
	}
	st := storetest.Open(t, dir, box)
	return side{st, acme.NewManager(st, nil)}
}

func pool(id, name, address string) model.Pool {
	return model.Pool{ID: id, Name: name, Algorithm: "round_robin", Members: []model.Member{{Address: address, Port: 80, Weight: 1, State: model.MemberEnabled}}}
}

func site(id, name, host, poolID string) model.Site {
	return model.Site{ID: id, Name: name, Enabled: true, Kind: model.KindHTTP, Hostnames: []string{host}, PoolID: poolID, AllowFrom: []string{}, Rules: []model.Rule{}}
}

func (s side) certificate(t *testing.T, source string, names ...string) {
	t.Helper()
	pair, err := certs.SelfSigned(names...)
	if err != nil {
		t.Fatal(err)
	}
	c := store.Certificate{ID: names[0][2:], Names: names, Source: source, Status: store.CertReady, NotAfter: pair.Leaf.NotAfter.Unix(), Chain: string(pair.Chain)}
	if err := s.st.SaveIssued(t.Context(), c, pair.Key); err != nil {
		t.Fatal(err)
	}
}

var identity = model.IdentityProvider{ID: "idp", Name: "Radish", Issuer: "https://id.test", ClientID: "f12", AuthorizationURL: "https://id.test/a",
	TokenURL: "https://id.test/t", KeysURL: "https://id.test/k", Groups: "groups"}

// original is an installation with something of everything.
func original(t *testing.T) side {
	s := newSide(t)
	c := &model.Config{Pools: []model.Pool{pool("p", "web", "192.0.2.1")}, Sites: []model.Site{site("s", "git", "git.one.test", "p")},
		Identity: []model.IdentityProvider{identity}, Settings: model.Settings{TrustedProxies: []string{"192.0.2.0/24"}, PublicHTTPSPort: 8443}}
	if err := s.st.ReplaceDraft(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	if err := s.st.SetClientSecret(t.Context(), store.ClientSecret{Provider: "idp", TokenURL: identity.TokenURL, Secret: "cl13nt"}); err != nil {
		t.Fatal(err)
	}
	s.certificate(t, store.SourceACME, "*.one.test")
	s.certificate(t, store.SourceImport, "*.two.test")
	if err := s.st.PutCertificate(t.Context(), store.Certificate{ID: "waiting", Names: []string{"*.three.test"}, Source: store.SourceACME, Status: store.CertPending, KeyKind: certs.ECDSA384}); err != nil {
		t.Fatal(err)
	}
	if err := s.m.SetAccount(t.Context(), acme.Account{Email: "a@one.test", Provider: "cloudflare", Fields: map[string]string{"token": "s3cret"}}); err != nil {
		t.Fatal(err)
	}
	return s
}

// load imports what the other side exports, without the slow encryption.
func (s side) load(t *testing.T, from side, o Options) ([]string, error) {
	t.Helper()
	var b Bundle
	if err := json.Unmarshal([]byte(asJSON(t, from.content(t))), &b); err != nil {
		t.Fatal(err)
	}
	return b.Import(t.Context(), s.st, s.m, o)
}

func (s side) content(t *testing.T) *Bundle {
	t.Helper()
	b, err := Collect(t.Context(), s.st, s.m)
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(b.Certificates, func(a, b Certificate) int { return strings.Compare(a.Names[0], b.Names[0]) })
	return b
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestARoundTripLosesNothing(t *testing.T) {
	from, to := original(t), newSide(t)
	file, err := from.content(t).Seal(passphrase)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(file, []byte("s3cret")) || bytes.Contains(file, []byte("git.one.test")) {
		t.Error("the file is readable")
	}
	b, err := Open(file, passphrase)
	if err != nil {
		t.Fatal(err)
	}
	notes, err := b.Import(t.Context(), to.st, to.m, Options{})
	if err != nil || len(notes) > 0 {
		t.Fatalf("%v %v", notes, err)
	}
	if secret, err := to.st.ClientSecret(t.Context(), "idp", identity.TokenURL); err != nil || string(secret) != "cl13nt" {
		t.Errorf("the client secret: %q %v", secret, err)
	}
	if want, got := asJSON(t, from.content(t)), asJSON(t, to.content(t)); want != got {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if notes, err := to.load(t, from, Options{}); err != nil || len(notes) != 4 || len(to.content(t).Certificates) != 3 {
		t.Errorf("a second import should only leave things out: %v %v", notes, err)
	}
}

func TestALabCopyLeavesTheOriginalAlone(t *testing.T) {
	from, to := original(t), newSide(t)
	if _, err := to.load(t, from, Options{Lab: true}); err != nil {
		t.Fatal(err)
	}
	got := to.content(t)
	if state := got.Config.Pools[0].Members[0].State; state != model.MemberOffline {
		t.Errorf("the member is %s", state)
	}
	if got.ACME != nil || len(got.Certificates) != 2 {
		t.Errorf("a lab got %+v and %d certificates", got.ACME, len(got.Certificates))
	}
	for _, c := range got.Certificates {
		if c.Source != store.SourceImport {
			t.Errorf("the lab would renew %v", c.Names)
		}
	}
}

func TestMergingKeepsWhatIsThere(t *testing.T) {
	from, to := original(t), newSide(t)
	c := &model.Config{Pools: []model.Pool{pool("p", "web", "198.51.100.9"), pool("q", "other", "198.51.100.1")}, Settings: model.Settings{PublicHTTPSPort: 443}}
	if err := to.st.ReplaceDraft(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	to.certificate(t, store.SourceImport, "*.one.test")
	notes, err := to.load(t, from, Options{Merge: true})
	if err != nil || len(notes) != 1 || !strings.Contains(notes[0], "*.one.test") {
		t.Errorf("%v %v", notes, err)
	}
	got := to.content(t).Config
	if len(got.Pools) != 2 || len(got.Sites) != 1 || got.Settings.PublicHTTPSPort != 443 || got.Pools[1].Members[0].Address != "192.0.2.1" {
		t.Errorf("merged: %s", asJSON(t, got))
	}
}

func TestANameTakenByAnotherObjectStopsTheMerge(t *testing.T) {
	from, to := original(t), newSide(t)
	if err := to.st.ReplaceDraft(t.Context(), &model.Config{Pools: []model.Pool{pool("other", "web", "198.51.100.9")}, Settings: model.Settings{PublicHTTPSPort: 443}}); err != nil {
		t.Fatal(err)
	}
	_, err := to.load(t, from, Options{Merge: true})
	var problems model.Problems
	if !errors.As(err, &problems) || !strings.Contains(err.Error(), `"web"`) {
		t.Errorf("a name clash: %v", err)
	}
	if got := to.content(t); len(got.Certificates) > 0 || got.ACME != nil || len(got.Config.Sites) > 0 {
		t.Error("a refused import left something behind")
	}
}

func TestExpiredCertificatesAreLeftOut(t *testing.T) {
	c := Certificate{Names: []string{"a.test"}, Source: store.SourceImport, Chain: "old", Key: "old"}
	if _, problem := c.convert(nil, false, false); problem == "" {
		t.Error("an unusable certificate was accepted")
	}
}

func TestFilesThatDoNotOpen(t *testing.T) {
	file := encrypt(t, `{}`)
	if _, err := Open(file, "another passphrase"); !errors.Is(err, ErrUnreadable) {
		t.Errorf("wrong passphrase: %v", err)
	}
	changed := bytes.Clone(file)
	changed[len(changed)-1] ^= 1
	if _, err := Open(changed, passphrase); !errors.Is(err, ErrUnreadable) {
		t.Errorf("a changed file: %v", err)
	}
	if _, err := Open([]byte("not a bundle"), passphrase); !errors.Is(err, ErrUnreadable) {
		t.Errorf("another file: %v", err)
	}
	for text, want := range map[string]error{`{"format":2}`: ErrNewer, `{"format":1,"config":{"later":[]}}`: ErrNewer, `{"format":1}`: ErrUnreadable, `[]`: ErrUnreadable} {
		if _, err := Open(encrypt(t, text), passphrase); !errors.Is(err, want) {
			t.Errorf("%s: %v", text, err)
		}
	}
	greedy := bytes.Replace(file, []byte(" 10\n"), []byte(" 19\n"), 1)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := Open(greedy, passphrase)
	runtime.ReadMemStats(&after)
	if used := after.TotalAlloc - before.TotalAlloc; !errors.Is(err, ErrUnreadable) || used > 100<<20 { // it asks for 512 MiB
		t.Errorf("a file that asks for too much memory: %v after using %d bytes", err, used)
	}
}

func encrypt(t *testing.T, text string) []byte {
	t.Helper()
	to, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		t.Fatal(err)
	}
	to.SetWorkFactor(10)
	var out bytes.Buffer
	w, err := age.Encrypt(&out, to)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}
