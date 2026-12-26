package e2e

// Certificates of F12's own authority, as a device sees them that trusts it.

import (
	"crypto/tls"
	"crypto/x509"
	"strconv"
	"testing"

	"github.com/roobir/f12/internal/authority"
	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/hosts"
	"github.com/roobir/f12/internal/model"
)

func TestOwnAuthorityOnAnotherHost(t *testing.T) {
	r := startRig(t, true)
	defer r.startAgent()()
	r.hostIs(hosts.Current)
	r.put("pools", "p", pool("p", member(t, named(t, "a"))))
	r.put("sites", "s", site("s", "nas.home.example", "p"))
	r.put("sites", "ip", site("ip", "192.0.2.5", "p"))
	r.commit()
	own := authority.NewService(r.store, r.ctl.Refresh)
	ask := func(want string) {
		t.Helper()
		r.eventually("the host to show the right certificate", func() bool {
			got := r.fleet.Check(map[string][]string{model.DefaultGroup: {"nas.home.example"}})
			return len(got) == 1 && want != "" && got[0].Names["nas.home.example"] == want
		})
	}
	for _, domains := range [][]string{{"home.example"}, {"home.example", "192.0.2.0/24"}} { // the second one replaces the first
		root, err := own.Create(t.Context(), "", domains)
		if err != nil {
			t.Fatal(err)
		}
		if len(domains) == 1 {
			if _, err := own.Order(t.Context(), certs.ECDSA256, []string{"*.home.example"}); err != nil {
				t.Fatal(err)
			}
			if err := r.ctl.Refresh(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		list, err := r.store.Certificates(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		about, err := certs.Describe([]byte(list[0].Chain))
		if err != nil {
			t.Fatal(err)
		}
		ask(about[0].SHA256)
		device := x509.NewCertPool()
		device.AddCert(root.Cert)
		c, err := tls.Dial("tcp", "127.0.0.1:"+strconv.Itoa(r.https), &tls.Config{RootCAs: device, ServerName: "nas.home.example"})
		if err != nil {
			t.Fatalf("a device that trusts the authority refuses: %v", err)
		}
		c.Close()
	}
	if got := r.who("nas.home.example"); got != "a" {
		t.Errorf("reached %q", got)
	}
}
