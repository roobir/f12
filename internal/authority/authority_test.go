package authority

import (
	"context"
	"crypto/x509"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/pki"
	"github.com/roobir/f12/internal/secrets"
	"github.com/roobir/f12/internal/store"
	"github.com/roobir/f12/internal/store/storetest"
)

func root(t *testing.T, domains ...string) *Root {
	t.Helper()
	r, err := New("Test", domains)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// trusted asks what a browser asks after someone trusted the authority.
func trusted(r *Root, leaf *x509.Certificate, name string) error {
	pool := x509.NewCertPool()
	pool.AddCert(r.Cert)
	_, err := leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: name})
	return err
}

func TestDevicesTrustWhatItSigns(t *testing.T) {
	r := root(t, "home.example", "*.lan", "192.168.1.0/24", "192.0.2.7")
	if want := []string{"home.example", "lan", "192.168.1.0/24", "192.0.2.7"}; !slices.Equal(r.Domains(), want) {
		t.Errorf("domains: %v", r.Domains())
	}
	for asked, names := range map[string][]string{"git.home.example": {"*.home.example", "home.example"}, "nas.lan": {"nas.lan"}, "192.168.1.5": {"192.168.1.5"}, "192.0.2.7": {"192.0.2.7", "a.lan"}} {
		pair, err := r.issue(certs.ECDSA256, names)
		if err != nil {
			t.Fatal(err)
		}
		if err := trusted(r, pair.Leaf, asked); err != nil {
			t.Errorf("%s: %v", asked, err)
		}
		if days := time.Until(pair.Leaf.NotAfter).Hours() / 24; days > 398 {
			t.Errorf("devices refuse a certificate for %.0f days", days)
		}
	}
}

// The limit has to hold against someone who has the key and does not ask F12.
func TestAStolenKeyIsOfLittleUse(t *testing.T) {
	r, onlyIP := root(t, "home.example"), root(t, "10.1.0.0/16")
	for name, by := range map[string]*Root{"www.bank.test": r, "home.example.bank.test": r, "nothome.example": r, "192.168.1.1": r, "2001:db8::1": r, "git.home.example": onlyIP, "10.2.0.1": onlyIP} {
		if _, err := by.issue(certs.ECDSA256, []string{name}); err == nil {
			t.Errorf("F12 signed %s", name)
		}
		pair, err := certs.Issue(certs.ECDSA256, []string{name}, time.Hour, &certs.Signer{Cert: by.Cert, Key: by.key})
		if err != nil {
			t.Fatal(err)
		}
		if trusted(by, pair.Leaf, name) == nil {
			t.Errorf("a device trusts %s", name)
		}
	}
}

func TestDomainsMustBeYourOwn(t *testing.T) {
	for _, d := range []string{"", "com", "co.uk", "github.io.", "not a name", "0.0.0.0/0", "::/0", "8.0.0.0/7", "1.2.3.4/99"} {
		if _, err := New("Test", []string{d}); err == nil {
			t.Errorf("%q was accepted", d)
		}
	}
	if _, err := New("Test", nil); err == nil {
		t.Error("an authority without a limit was made")
	}
	for _, d := range []string{"home.arpa", "internal", "example.co.uk", "10.0.0.0/8", "fc00::/7", "fd00:1::/64"} {
		root(t, d)
	}
}

func TestHostsAndSitesNeverMix(t *testing.T) {
	inside, err := pki.NewRoot()
	if err != nil {
		t.Fatal(err)
	}
	text, _ := inside.Encode()
	if _, err := Parse(text); err == nil {
		t.Error("the authority of the hosts was taken for the one of the sites")
	}
}

type rig struct {
	*Service
	published int
}

func newRig(t *testing.T) *rig {
	t.Helper()
	box, err := secrets.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{}
	r.Service = NewService(storetest.Open(t, t.TempDir(), box), func(context.Context) error { r.published++; return nil })
	return r
}

func TestANewAuthoritySignsEverythingAgain(t *testing.T) {
	r, ctx := newRig(t), t.Context()
	if _, err := r.Order(ctx, certs.ECDSA256, []string{"a.home.example"}); !errors.Is(err, ErrNone) {
		t.Errorf("signed without an authority: %v", err)
	}
	if _, err := r.Create(ctx, "", []string{"home.example"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Order(ctx, certs.ECDSA384, []string{"*.home.example"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Create(ctx, "", []string{"other.example"}); err == nil || !strings.Contains(err.Error(), "*.home.example") {
		t.Errorf("a certificate in use lost its authority: %v", err)
	}
	if r.Delete(ctx) == nil {
		t.Error("deleted an authority in use")
	}
	second, err := r.Create(ctx, "", []string{"other.example", "home.example"})
	if err != nil {
		t.Fatal(err)
	}
	list, _ := r.store.Certificates(ctx)
	leaf, err := certs.Leaf([]byte(list[0].Chain))
	if err != nil || trusted(second, leaf, "git.home.example") != nil || r.published != 1 || leaf.PublicKey == nil {
		t.Errorf("%v, published %d times", err, r.published)
	}
	if err := r.renew(ctx); err != nil || r.published != 1 {
		t.Errorf("renewed without a reason: %v", err)
	}
	if err := errors.Join(r.store.DeleteCertificate(ctx, list[0].ID), r.Delete(ctx)); err != nil {
		t.Error(err)
	}
	if _, err := r.Get(ctx); !errors.Is(err, ErrNone) {
		t.Errorf("the authority is still there: %v", err)
	}
}

func TestDue(t *testing.T) {
	r := root(t, "home.example")
	pair, err := r.issue(certs.ECDSA256, []string{"home.example"})
	if err != nil {
		t.Fatal(err)
	}
	c := store.Certificate{Chain: string(pair.Chain)}
	for days, want := range map[int]bool{0: false, 59: false, 61: true, 200: true} {
		if due(r, c, time.Now().AddDate(0, 0, days)) != want {
			t.Errorf("after %d days", days)
		}
	}
	if !due(root(t, "home.example"), c, time.Now()) {
		t.Error("a certificate of an earlier authority stays")
	}
}

func TestAddressesAreNotHostnames(t *testing.T) {
	pair, err := certs.SelfSigned("192.0.2.1")
	if err != nil || len(pair.Leaf.DNSNames) != 0 || !pair.Leaf.IPAddresses[0].Equal(net.IPv4(192, 0, 2, 1)) {
		t.Errorf("%v %+v", err, pair)
	}
}
