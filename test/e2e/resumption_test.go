package e2e

import (
	"crypto/tls"
	"io"
	"net/http"
	"testing"

	"github.com/roobir/f12/internal/model"
)

// A visitor who came before the site asked for a certificate must not get back in with the old
// session (GHSA-cgpp-6xcr-2533 of Envoy, open in 1.40.2).
func TestOldSessionsNeedTheNewCertificate(t *testing.T) {
	for _, version := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
		t.Run(tls.VersionName(version), func(t *testing.T) {
			r := start(t)
			ca, good := clientCA(t)
			r.put("pools", "p", pool("p", member(t, named(t, "inside"))))
			r.put("sites", "s", site("s", "x.test", "p"))
			r.commit()
			sessions := tls.NewLRUClientSessionCache(10)
			ask := func(certs ...tls.Certificate) (status int, resumed bool) {
				c := r.client() // a new connection each time
				config := c.Transport.(*http.Transport).TLSClientConfig
				config.ServerName, config.MaxVersion, config.ClientSessionCache, config.Certificates = "x.test", version, sessions, certs
				res, err := c.Get(r.url("x.test", "/"))
				if err != nil {
					return 0, false
				}
				defer res.Body.Close()
				_, _ = io.Copy(io.Discard, res.Body) // the ticket of TLS 1.3 arrives with the answer
				return res.StatusCode, res.TLS.DidResume
			}
			ask()
			if status, resumed := ask(); status != 200 || !resumed {
				t.Fatalf("the session was not resumed, so this shows nothing: %d", status)
			}
			r.put("tls", "strict", model.TLSProfile{ID: "strict", Name: "strict", MinVersion: "1.2", ClientCAPEM: ca})
			s := site("s", "x.test", "p")
			s.TLSID = "strict"
			r.put("sites", "s", s)
			r.commit()
			if status, resumed := ask(); status == 200 {
				t.Errorf("the old session opened the site, resumed: %v", resumed)
			}
			if status, _ := ask(good); status != 200 {
				t.Errorf("with a certificate: %d", status)
			}
		})
	}
}
