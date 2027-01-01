package hosts

// What the port for hosts takes at once, and from whom.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/roobir/f12/internal/link"
	"github.com/roobir/f12/internal/pki"
)

func TestOneHostCannotFillTheMemory(t *testing.T) {
	r := newRig(t)
	_, greedy := r.join(r.invite("greedy", "dmz", time.Minute))
	_, other := r.join(r.invite("other", "dmz", time.Minute))
	ends := []*io.PipeWriter{}
	for range atOnce {
		body, end := io.Pipe()
		ends = append(ends, end)
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+r.address+link.ReportPath, body)
		patient := &http.Client{Transport: greedy.http.Transport}
		go func() {
			if res, err := patient.Do(req); err == nil {
				res.Body.Close()
			}
		}()
		_, _ = io.WriteString(end, `{"version":"`) // and then nothing more
	}
	busy := func() int {
		r.service.mu.Lock()
		defer r.service.mu.Unlock()
		most := 0
		for _, st := range r.service.state {
			most = max(most, len(st.busy))
		}
		return most
	}
	for end := time.Now().Add(20 * time.Second); busy() < atOnce; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%d requests arrived", busy())
		}
	}
	transport := greedy.http.Transport.(*http.Transport).Clone() // another connection is no way around it
	again, answered := &peer{r, &http.Client{Transport: transport}}, make(chan int)
	go func() {
		status, _ := again.call(http.MethodPost, link.ReportPath, link.Report{})
		answered <- status
	}()
	select {
	case status := <-answered:
		t.Errorf("one more was read at once: %d", status)
	case <-time.After(time.Second):
	}
	if status, _ := other.call(http.MethodPost, link.ReportPath, link.Report{}); status != http.StatusOK {
		t.Errorf("another host has to wait as well: %d", status)
	}
	for _, end := range ends {
		end.Close()
	}
	if status := <-answered; status != http.StatusOK {
		t.Errorf("after the others: %d", status)
	}
}

func TestEveryPathNeedsAHostThatIsKnown(t *testing.T) {
	r := newRig(t)
	code := r.invite("edge", "dmz", time.Minute)
	nobody := &peer{r, client(pki.Joining(code.Fingerprint))}
	_, gone := r.join(code)
	list, _ := r.service.List(t.Context())
	if _, err := r.service.Remove(t.Context(), list[0].ID); err != nil {
		t.Fatal(err)
	}
	for path, method := range map[string]string{link.RenewPath: "POST", link.ConfigPath: "GET", link.BlockPath: "GET", link.ReportPath: "POST", link.AttackPath: "POST",
		link.AccessPath: "POST", link.UpdatePath + "0.1.0/f12": "GET", link.RulesPath + "4.25.3": "GET"} {
		if status, _ := nobody.call(method, path, nil); status != http.StatusUnauthorized {
			t.Errorf("%s without a certificate: %d", path, status)
		}
		if status, _ := gone.call(method, path, nil); status != http.StatusForbidden {
			t.Errorf("%s from a removed host: %d", path, status)
		}
	}
}

// A new host asks for a certificate, but not for what it may do.
func TestAHostGetsNoOtherRights(t *testing.T) {
	r := newRig(t)
	code := r.invite("edge", "dmz", time.Minute)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: pki.ControlName}, DNSNames: []string{pki.ControlName},
		ExtraExtensions: []pkix.Extension{{Id: []int{2, 5, 29, 19}, Critical: true, Value: []byte{0x30, 0x03, 0x01, 0x01, 0xff}}}}, key)
	if err != nil {
		t.Fatal(err)
	}
	p := &peer{r, client(pki.Joining(code.Fingerprint))}
	status, body := p.call(http.MethodPost, link.JoinPath, link.JoinRequest{Secret: code.Secret, Request: csr, Version: "0.1.0"})
	var got link.Certificate
	if err := json.Unmarshal(body, &got); err != nil || status != http.StatusOK {
		t.Fatal(status, err)
	}
	block, _ := pem.Decode(got.Certificate)
	c, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Verify(x509.VerifyOptions{Roots: r.service.root.Pool(), KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Error(err)
	}
	if c.IsCA || len(c.DNSNames) != 0 || c.Subject.CommonName == pki.ControlName || len(c.ExtKeyUsage) != 1 || c.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth {
		t.Errorf("CA %v, names %v, subject %s, usage %v", c.IsCA, c.DNSNames, c.Subject, c.ExtKeyUsage)
	}
}
