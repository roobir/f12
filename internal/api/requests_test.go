package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

// signed is the answer of an authority to a request.
func signed(t *testing.T, csr string, names ...string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(csr))
	if block == nil {
		t.Fatalf("not a request: %s", csr)
	}
	r, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		names = r.DNSNames
	}
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: big.NewInt(2), Subject: r.Subject, DNSNames: names,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}, ca, r.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]string{"chain": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))})
	return string(raw)
}

type asked struct{ ID, CSR string }

func (r *rig) ask(path, body string) (out asked) {
	r.t.Helper()
	if err := json.Unmarshal([]byte(r.expect(200, "POST", path, body)), &out); err != nil {
		r.t.Fatal(err)
	}
	return out
}

func TestCertificateRequest(t *testing.T) {
	r := newRig(t)
	r.setUp()
	r.expect(422, "POST", "/api/v1/certificates/requests", `{"names":["pay.example.test"],"kind":"dsa"}`)
	first := r.ask("/api/v1/certificates/requests", `{"names":["pay.example.test"],"kind":"ecdsa-p256","subject":{"organization":"Bank","country":"AE"}}`)
	if out := r.expect(200, "GET", "/api/v1/certificates/"+first.ID+"/request", ""); strings.Contains(out, "PRIVATE") || strings.Contains(out, `"key"`) {
		t.Fatalf("the key got out: %s", out)
	}
	other := r.ask("/api/v1/certificates/requests", `{"names":["other.example.test"],"kind":"ecdsa-p256"}`)
	path := "/api/v1/certificates/" + first.ID
	r.expect(422, "PUT", path+"/signed", signed(t, other.CSR))                     // for another key
	r.expect(422, "PUT", path+"/signed", signed(t, first.CSR, "www.example.test")) // for another name
	r.expect(200, "PUT", path+"/signed", signed(t, first.CSR))
	r.expect(404, "PUT", path+"/signed", signed(t, first.CSR)) // the request is closed

	// A renewal has a new key, and the old certificate stays until it is there.
	next := r.ask(path+"/request", "")
	if next.CSR == first.CSR {
		t.Error("the renewal uses the same request")
	}
	r.expect(409, "POST", path+"/request", "")
	if out := r.expect(200, "GET", "/api/v1/certificates", ""); !strings.Contains(out, `"status":"ready"`) || !strings.Contains(out, `"requested":true`) {
		t.Errorf("the certificate in use is gone: %s", out)
	}
	r.expect(200, "PUT", path+"/signed", signed(t, next.CSR))

	// Dropping a first request removes everything.
	r.expect(204, "DELETE", "/api/v1/certificates/"+other.ID+"/request", "")
	if out := r.expect(200, "GET", "/api/v1/certificates", ""); strings.Contains(out, "other.example.test") {
		t.Error("the dropped request is still listed")
	}
}
