package e2e

// Changes to nothing but a listener or a certificate. Envoy then asks again for what belongs to
// them, and must get an answer even if that is the same as before.

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/roobir/f12/internal/certs"
	"github.com/roobir/f12/internal/model"
	"github.com/roobir/f12/internal/store"
)

func (r *rig) certificate(id, name string) {
	r.t.Helper()
	pair, err := certs.SelfSigned(name)
	if err != nil {
		r.t.Fatal(err)
	}
	c := store.Certificate{ID: id, Names: []string{name}, Source: store.SourceImport, Status: store.CertReady, NotAfter: pair.Leaf.NotAfter.Unix(), Chain: string(pair.Chain)}
	if err := r.store.SaveIssued(r.t.Context(), c, pair.Key); err != nil {
		r.t.Fatal(err)
	}
}

// confirmed runs a change and fails if Envoy does not confirm it soon.
func (r *rig) confirmed(what string, change func() error) {
	r.t.Helper()
	start := time.Now()
	if err := change(); err != nil {
		r.t.Errorf("%s: %v", what, err)
	} else if took := time.Since(start); took > 5*time.Second {
		r.t.Errorf("%s took %s", what, took)
	}
}

func TestChangingOnlyAListenerOrACertificate(t *testing.T) {
	r := start(t)
	backend := httptest.NewServer(http.HandlerFunc(showHeaders))
	t.Cleanup(backend.Close)
	r.put("pools", "p", pool("p", member(t, backend)))
	profile := model.TLSProfile{ID: "tls", Name: "tls", MinVersion: "1.2"}
	r.put("tls", "tls", profile)
	s := site("s", "x.test", "p")
	s.TLSID = "tls"
	r.put("sites", "s", s)
	r.certificate("one", "x.test")
	r.commit()

	commit := func() error { _, err := r.ctl.Commit(t.Context(), "test", ""); return err }
	refresh := func() error { return r.ctl.Refresh(t.Context()) }
	profile.MinVersion = "1.3"
	r.put("tls", "tls", profile)
	r.confirmed("a newer TLS version", commit)
	r.put("settings", store.SettingsID, model.Settings{TrustedProxies: []string{"10.0.0.0/8"}, PublicHTTPSPort: r.https, HTTP3: true})
	r.confirmed("a trusted proxy", commit)
	r.certificate("one", "x.test")
	r.confirmed("a renewed certificate", refresh)
	r.certificate("two", "*.x.test")
	r.put("sites", "t", site("t", "y.x.test", "p"))
	r.confirmed("another certificate", commit)
	if err := r.store.DeleteCertificate(t.Context(), "two"); err != nil {
		t.Fatal(err)
	}
	r.confirmed("a removed certificate", refresh)

	c := r.client()
	c.Transport.(*http.Transport).TLSClientConfig.MaxVersion = tls.VersionTLS12
	if res, err := c.Get(r.url("x.test", "/")); err == nil {
		res.Body.Close()
		t.Error("TLS 1.2 still works")
	}
	if res, _ := r.get(r.url("x.test", "/")); res.StatusCode != 200 {
		t.Errorf("afterwards: %d", res.StatusCode)
	}
}
