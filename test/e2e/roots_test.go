package e2e

// Servers whose certificate comes from an authority that everybody trusts, so nobody enters a CA.

import (
	"crypto/tls"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/roots"
)

// known belongs to the one site whose server has a certificate from a trusted authority.
var known, errKnown = certs.SelfSigned("known.test")

// trusted places the list of authorities that the system of a real installation has.
func (r *rig) trusted() string {
	r.t.Helper()
	provider := httptest.NewTLSServer(nil) // all of these have the same certificate
	defer provider.Close()
	list := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: provider.Certificate().Raw}), known.Chain...)
	if err := os.WriteFile(roots.File(r.dir), list, 0o600); err != nil {
		r.t.Fatal(err)
	}
	return roots.File(r.dir)
}

func TestPublicAuthorities(t *testing.T) {
	r := start(t)
	stranger, err := certs.SelfSigned("stranger.test")
	if err != nil || errKnown != nil {
		t.Fatal(err, errKnown)
	}
	for id, c := range map[string]*certs.Pair{"known": known, "stranger": stranger} {
		pair, err := tls.X509KeyPair(c.Chain, c.Key)
		if err != nil {
			t.Fatal(err)
		}
		backend := httptest.NewUnstartedServer(http.HandlerFunc(showHeaders))
		backend.TLS = &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS13}
		backend.StartTLS()
		t.Cleanup(backend.Close)
		p := pool(id, member(t, backend))
		p.UpstreamTLS = model.UpstreamTLS{Enabled: true, Verify: true}
		r.put("pools", id, p)
		r.put("sites", id, site(id, id+".test", id))
	}
	r.put("sites", "misnamed", site("misnamed", "misnamed.test", "known"))
	r.commit()
	for host, want := range map[string]int{"known.test": 200, "stranger.test": 503, "misnamed.test": 503} {
		if res, body := r.get(r.url(host, "/")); res.StatusCode != want {
			t.Errorf("%s: %d, want %d: %.200s", host, res.StatusCode, want, body)
		}
	}
}

func TestSignInWithPublicProvider(t *testing.T) {
	r, p := private(t)
	settings := p.settings()
	settings.CAPEM = ""
	r.put("identity", "idp", settings)
	r.commit()
	if res, body := r.browser().open(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("%d %.200s", res.StatusCode, body)
	}
}
